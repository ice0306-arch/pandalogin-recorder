package session

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/nats-io/nats.go/jetstream"
	"github.com/vodlabs-io/recorder/internal/streamer"
)

type broadcastHold struct {
	StartedAt int64 `json:"started_at"`
	StoppedAt int64 `json:"stopped_at"`
}

func holdKey(key streamer.StreamerKey) string { return key.KVKey() + ".manual_stop" }

// ActiveRecordingDir returns only this worker's published output directory.
// Neither HTTP nor RPC clients can supply a path to the preview encoder.
func (r *Registry) ActiveRecordingDir(key streamer.StreamerKey) string {
	if r == nil || !key.Valid() {
		return ""
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	if w := r.workers[key]; w != nil {
		return w.OutDir()
	}
	return ""
}
func (r *Registry) StopCurrent(ctx context.Context, key streamer.StreamerKey) error {
	r.manualMu.Lock()
	defer r.manualMu.Unlock()
	if !key.Valid() {
		return errors.New("방송자 정보가 올바르지 않습니다")
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	w := r.workers[key]
	if w == nil {
		return errors.New("현재 녹화 중인 방송이 아닙니다")
	}
	str := w.str.Load()
	if str == nil {
		return errors.New("녹화를 준비 중입니다. 잠시 뒤 다시 시도해 주세요")
	}
	started := str.LastLiveStart
	if started == 0 {
		started = str.LiveMetadata.StartedAt
	}
	data, _ := json.Marshal(broadcastHold{StartedAt: started, StoppedAt: time.Now().Unix()})
	if _, err := r.kv.Put(ctx, holdKey(key), data); err != nil {
		return fmt.Errorf("이번 방송의 중지 상태를 저장하지 못했습니다: %w", err)
	}
	r.store.SetStoppedByUser(ctx, key, true)
	w.stopWith(stopUserFinished)
	return nil
}
func (r *Registry) ResumeCurrent(ctx context.Context, key streamer.StreamerKey) error {
	r.manualMu.Lock()
	defer r.manualMu.Unlock()
	if !key.Valid() {
		return errors.New("방송자 정보가 올바르지 않습니다")
	}
	if r.IsRecording(key) {
		return errors.New("녹화 종료 처리 중입니다. 잠시 뒤 다시 시도해 주세요")
	}
	if !r.streamersFile.OptionsFor(streamer.StreamerRef{StreamerKey: key}).Record {
		return errors.New("자동 녹화 토글을 켠 뒤 다시 녹화를 눌러 주세요")
	}
	if err := r.kv.Delete(ctx, holdKey(key)); err != nil && !errors.Is(err, jetstream.ErrKeyNotFound) && !errors.Is(err, jetstream.ErrKeyDeleted) {
		return err
	}
	r.store.SetStoppedByUser(ctx, key, false)
	return nil
}

// Restricted/unknown/paused updates are not evidence of a new broadcast. Only
// an observed offline transition or a start time after the stop releases it.
func (r *Registry) heldForBroadcast(ctx context.Context, str streamer.StreamerState) (bool, error) {
	r.manualMu.Lock()
	defer r.manualMu.Unlock()
	if r.kv == nil {
		return false, nil
	}
	e, err := r.kv.Get(ctx, holdKey(str.StreamerKey))
	if errors.Is(err, jetstream.ErrKeyNotFound) || errors.Is(err, jetstream.ErrKeyDeleted) {
		r.store.SetStoppedByUser(ctx, str.StreamerKey, false)
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var hold broadcastHold
	if err := json.Unmarshal(e.Value(), &hold); err != nil {
		return true, err
	}
	started := str.LastLiveStart
	if started == 0 {
		started = str.LiveMetadata.StartedAt
	}
	if str.Status == streamer.StatusOffline || str.Status == streamer.StatusRemoved || (started > hold.StoppedAt && started > hold.StartedAt) {
		if err := r.kv.Delete(ctx, holdKey(str.StreamerKey)); err != nil {
			return true, err
		}
		r.store.SetStoppedByUser(ctx, str.StreamerKey, false)
		return false, nil
	}
	r.store.SetStoppedByUser(ctx, str.StreamerKey, true)
	return true, nil
}
