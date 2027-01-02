// Contract checks against the actual pinned desktop bundle, without macOS.
// Usage: node scripts/test-personal-ui.cjs '/path/to/PandaLogin Recorder.app'
const fs = require('node:fs');
const vm = require('node:vm');
const assert = require('node:assert/strict');
const path = require('node:path');
const file = path.join(process.argv[2], 'Contents/Resources/app/views/mainview/assets/index-B_KcQFV4.js');
const bundle = fs.readFileSync(file, 'utf8');
function nodes(tree, type) {
  const found = [];
  function visit(node) {
    if (!node || typeof node !== 'object') return;
    if (Array.isArray(node)) { node.forEach(visit); return; }
    if (node.type === type) found.push(node);
    for (const child of [].concat(node.props?.children ?? [])) visit(child);
  }
  visit(tree); return found;
}
function renderer() {
  const states = [], dependencies = [], cleanup = [];
  let cursor = 0, effects = [], changed = false;
  return {
    hooks: {
      useState(initial) {
        const index = cursor++;
        if (!(index in states)) states[index] = typeof initial === 'function' ? initial() : initial;
        return [states[index], (value) => {
          const next = typeof value === 'function' ? value(states[index]) : value;
          if (!Object.is(next, states[index])) { states[index] = next; changed = true; }
        }];
      },
      useRef(initial) {
        const index = cursor++;
        if (!(index in states)) states[index] = {current:initial};
        return states[index];
      },
      useEffect(callback, deps) {
        const index = cursor++;
        if (!dependencies[index] || deps.some((d, i) => !Object.is(d, dependencies[index][i]))) {
          dependencies[index] = [...deps];
          effects.push(() => { cleanup[index]?.(); cleanup[index] = callback(); });
        }
      },
    },
    render(fn, props) {
      for (let i = 0; i < 5; i++) {
        cursor = 0; effects = []; changed = false;
        const tree = fn(props);
        effects.forEach((effect) => effect());
        if (!changed) return tree;
      }
      throw new Error('render failed to settle');
    },
  };
}
const memory = new Map();
const storage = { getItem: (key) => memory.get(key) ?? null, setItem: (key, value) => memory.set(key, value) };
const events = new EventTarget();
const window = { localStorage: storage, addEventListener: events.addEventListener.bind(events), removeEventListener: events.removeEventListener.bind(events), dispatchEvent: events.dispatchEvent.bind(events) };
class CustomEvent extends Event { constructor(name, options) { super(name); this.detail = options.detail; } }
const context = { window, localStorage: storage, CustomEvent, V8: 'expanded', z8: (s) => s.activity === 'recording' || s.activity === 'lagging', wT: (p) => p === 'soop' ? 'SOOP' : p };
for (const name of ['j8', 'M8', 'N8', 'P8', 'Z', 'On', 'B8', 'a3', 'K8']) context[name] = name;
context.X = { jsx: (type, props, key) => ({ type, props, key }), jsxs: (type, props, key) => ({ type, props, key }) };
const cards = renderer(); context.z = cards.hooks;
let start = bundle.indexOf('var q8=(()=>{'), end = bundle.indexOf('var J8=y()', start);
assert(start >= 0 && end > start);
const renderCards = vm.runInNewContext(bundle.slice(start, end) + 'q8', context);
const jobs = Array.from({ length: 27 }, (_, i) => ({ platform: i % 2 ? 'soop' : 'pandalive', activity: 'recording', username: String(i) }));
const props = { streamers: jobs, usernameFilter: '', platformFilter: 'all', onPlatformChange: () => {}, onUsernameClick: () => {} };
let tree = cards.render(renderCards, props);
const cardIDs = () => nodes(tree, 'K8').map((n) => n.props.s.username);
const next = () => { nodes(tree, 'Z').find((n) => n.props['aria-label'] === '다음 녹화 카드').props.onClick(); tree = cards.render(renderCards, props); };
assert.equal(cardIDs().length, 12); assert.equal(cardIDs()[0], '0');
assert(nodes(tree, 'On').some((n) => n.props.children === 27));
assert.equal(nodes(tree, 'B8')[0].props.ids.length, 27);
next(); assert.equal(cardIDs().length, 12); assert.equal(cardIDs()[0], '12');
next(); assert.equal(cardIDs().length, 3); assert.equal(cardIDs()[0], '24');
assert.equal(nodes(tree, 'Z').find((n) => n.props['aria-label'] === '다음 녹화 카드').props.title, '처음 페이지로');
next(); assert.equal(cardIDs()[0], '0');
nodes(tree, 'Z').find((n) => n.props['aria-label'] === '이전 녹화 카드').props.onClick();
tree = cards.render(renderCards, props); assert.equal(cardIDs()[0], '24');
props.platformFilter = 'soop'; tree = cards.render(renderCards, props);
assert.equal(cardIDs().length, 12); assert.equal(cardIDs()[0], '1');
next(); assert.deepEqual(cardIDs(), ['25']);
props.streamers = [jobs[1]]; tree = cards.render(renderCards, props);
assert.equal(cardIDs().length, 1); assert.equal(nodes(tree, 'nav').length, 0);
assert.equal(cards.render(renderCards, { ...props, streamers: [] }), null);

// The options hook must survive a remount and sync simultaneously mounted dialogs.
start = bundle.indexOf('var {usePersonalAddPlatforms,PlatformVisibilityOptions}=(()=>{');
end = bundle.indexOf('function Fb(', start);
assert(start >= 0 && end > start);
const allPlatforms = [{ name: 'soop' }, { name: 'pandalive' }, { name: 'youtube' }];
function mountPreferences() {
  const host = renderer();
  const ctx = { ...context, z: host.hooks };
  const api = vm.runInNewContext(bundle.slice(start, end) + '({usePersonalAddPlatforms,PlatformVisibilityOptions})', ctx);
  const read = () => host.render(api.usePersonalAddPlatforms, allPlatforms);
  return { host, api, read };
}
const first = mountPreferences(), second = mountPreferences();
let a = first.read(), b = second.read(); assert.equal(a.platforms.length, 3); assert.equal(b.platforms.length, 3);
a.updateSelection(['soop']);
a = first.read(); b = second.read();
assert.equal(a.platforms.length, 1); assert.equal(b.platforms[0].name, 'soop'); assert.equal(b.platforms.length, 1);
const reloaded = mountPreferences(); assert.equal(reloaded.read().platforms.length, 1);
let options = first.api.PlatformVisibilityOptions({ allPlatforms, ...a });
assert.equal(nodes(options, 'input').filter((n) => n.props.checked).length, 1);
nodes(options, 'Z').find((n) => n.props.children === 'SOOP·팬더티비만').props.onClick();
a = first.read(); assert.equal(a.platforms.length, 2);
a.updateSelection([]); a = first.read(); assert.equal(a.platforms.length, 0);
a.updateSelection(null); a = first.read(); assert.equal(a.platforms.length, 3);
assert(bundle.includes('if(!p||!e||!r.some(e=>e.name===p)){'));
assert(bundle.includes('value:r.some(e=>e.name===p)?p:null,onValueChange:'));
console.log('Desktop bundle passed: 12-card pages, wraparound, filter/reset/clamp, persistent platform choices, cross-dialog sync, and hidden-platform guards.');

// The recording controls call dedicated stop/resume endpoints, never toggles.
const controlHost=renderer();let stopped=0,resumed=0;
const controlClient={stopCurrentRecording:async()=>{stopped++},resumeCurrentRecording:async()=>{resumed++}};
const controlContext={...context,z:controlHost.hooks,ul:{createPortal:(tree)=>tree},y:()=>controlClient,document:{body:{}}};
start=bundle.indexOf('var {RecordingCardControls,ResumeRecordingButton}=(()=>{');end=bundle.indexOf('function K8(',start);
assert(start>=0&&end>start);
const {RecordingCardControls:Controls,ResumeRecordingButton:Resume}=vm.runInNewContext(bundle.slice(start,end)+'({RecordingCardControls,ResumeRecordingButton})',controlContext);
let controls=controlHost.render(Controls,{s:jobs[0],children:null});
nodes(controls,'Z').find((n)=>n.props.children==='녹화 종료').props.onClick();
assert.equal(stopped,1);
controls=controlHost.render(Controls,{s:{...jobs[0],activity:'monitoring',stoppedByUser:true},children:null});
assert.equal(nodes(controls,'Z').length,0);
const resumeHost=renderer(); controlContext.z=resumeHost.hooks;
// Use a separate component mount, as in the broadcaster table.
const ResumeMounted=vm.runInNewContext(bundle.slice(start,end)+'ResumeRecordingButton',controlContext);
let resume=resumeHost.render(ResumeMounted,{s:{...jobs[0],record:true,activity:'monitoring',stoppedByUser:true}});
nodes(resume,'Z').find((n)=>n.props.children==='다시 녹화').props.onClick();
assert.equal(resumed,1);
props.platformFilter='all';
props.streamers=[{...jobs[0],activity:'monitoring',stoppedByUser:true}];
assert.equal(cards.render(renderCards,props),null);
props.streamers=[{...jobs[0],activity:'processing',stoppedByUser:true}];
assert.equal(nodes(cards.render(renderCards,props),'K8').length,1);
assert(bundle.includes('X.jsx(ResumeRecordingButton,{s:t,disabled:e})'));
assert(bundle.includes('title:e.username,children:[`ID: `'));
assert(bundle.includes('recordingPreviewUrl:(p,u)=>M?.recordingPreview(p,u)'));
console.log('Desktop recording controls passed: dedicated stop/resume actions and local preview URL binding.');
