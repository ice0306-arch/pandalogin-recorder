#!/usr/bin/env python3
"""Compile source card pagination and platform options into the pinned desktop UI.
The existing native SDK and remaining UI are preserved. Refuse unknown bundles.
"""
import hashlib
import pathlib
import re
import subprocess
import sys

app = pathlib.Path(sys.argv[1]).resolve()
bun = sys.argv[2]
root = pathlib.Path(__file__).resolve().parent.parent
asset = app / 'Contents/Resources/app/views/mainview/assets/index-B_KcQFV4.js'
s = asset.read_text()
# Hash pins both the React/SDK aliases and the targeted component/call site.
assert hashlib.sha256(asset.read_bytes()).hexdigest() == '78989696e40b425594d2f758f67f2a44f1e5d0031d08debc8df79a50759f5094', 'unexpected upstream UI bundle'

def compile_ts(source, loader):
    return subprocess.run([bun, '-e', "const s=await Bun.stdin.text();console.log(new Bun.Transpiler({loader:process.argv[1],target:'browser',tsconfig:{compilerOptions:{jsx:'react-jsx'}}}).transformSync(s));", loader], input=source, text=True, capture_output=True, check=True).stdout

helpers = compile_ts((root / 'ui/mainview/screens/Dashboard/platform-jobs.ts').read_text().replace('export ', ''), 'ts')
source = (root / 'ui/mainview/screens/Dashboard/job-cards.tsx').read_text()
component = source[source.index('export function JobCards'):source.index('export default JobCards')].replace('export ', '')
component = compile_ts(component, 'tsx')
component = re.sub(r'\bjsx_[a-zA-Z0-9_]+', 'X.jsx', component)
component = re.sub(r'\bjsxs_[a-zA-Z0-9_]+', 'X.jsxs', component)
assert 'jsxDEV' not in component
aliases = '''const useState=z.useState,useEffect=z.useEffect,EXPAND_KEY=V8,isWriting=z8,
  Accordion=j8,AccordionItem=M8,AccordionTrigger=N8,AccordionContent=P8,
  Button=Z,Badge=On,TotalSpeed=B8,TriangleAlert=a3,JobCard=K8,platformDisplayName=wT;'''
start = s.index('function q8({streamers:')
end = s.index('var J8=y()', start)
s = s[:start] + 'var q8=(()=>{' + aliases + helpers + component + 'return JobCards;})();' + s[end:]
old = 'X.jsx(q8,{streamers:e,usernameFilter:ve,onUsernameClick:'
assert s.count(old) == 1
s = s.replace(old, 'X.jsx(q8,{streamers:e,usernameFilter:ve,platformFilter:ye,onPlatformChange:p=>be(`platform`,p===`all`?void 0:p),onUsernameClick:')
# Keep platform-selection hooks and options compiled from their real source.
selection = (root / 'ui/mainview/lib/add-platform-selection.ts').read_text().replace('export ', '')
options = (root / 'ui/mainview/components/add-platform-options.tsx').read_text()
options = re.sub(r'^import[\s\S]*?from ["\'][^"\']+["\']\n', '', options, flags=re.M).replace('export ', '')
options = compile_ts(options, 'tsx')
options = re.sub(r'\bjsx_[a-zA-Z0-9_]+', 'X.jsx', options)
options = re.sub(r'\bjsxs_[a-zA-Z0-9_]+', 'X.jsxs', options)
assert 'jsxDEV' not in options and 'import ' not in options
hook_bundle = ('var {usePersonalAddPlatforms,PlatformVisibilityOptions}=(()=>{'
    'const useState=z.useState,useEffect=z.useEffect,Button=Z,platformDisplayName=wT;'
    + compile_ts(selection, 'ts') + options + 'return {usePersonalAddPlatforms,PlatformVisibilityOptions};})();')
a = s.index('function Fb({disabled:')
b = s.index('function Ib({onChoose:', a)
add = s[a:b]
def patch_add(old, new):
    global add
    assert add.count(old) == 1, f'unexpected add dialog: {old[:80]}'
    add = add.replace(old, new)
patch_add('let r=$(e=>e.platforms),i=',
    'let _personalAll=$(e=>e.platforms),_personalPrefs=usePersonalAddPlatforms(_personalAll),r=_personalPrefs.platforms,i=')
patch_add('c=r.some(e=>e.follows!=null)', 'c=_personalAll.some(e=>e.follows!=null)')
patch_add('m(r[0]?.name??``)', 'm(r.find(e=>!ET(e.name))?.name??``)')
patch_add('if(!p||!e){', 'if(!p||!e||!r.some(e=>e.name===p)){')
patch_add('value:p||null,onValueChange:', 'value:r.some(e=>e.name===p)?p:null,onValueChange:')
patch_add('children:[X.jsx(Pb,{value:`url`,',
    'children:[X.jsx(PlatformVisibilityOptions,{allPlatforms:_personalAll,..._personalPrefs}),X.jsx(Pb,{value:`url`,')
s = s[:a] + hook_bundle + add + s[b:]
old = 'function Ib({onChoose:e,onAccounts:t}){let n=$(e=>e.platforms),r='
assert s.count(old) == 1
s = s.replace(old, 'function Ib({onChoose:e,onAccounts:t}){let n=usePersonalAddPlatforms($(e=>e.platforms)).platforms,r=')

# The hovered card reads only an authenticated local recording preview.
preview_helpers = compile_ts((root / 'ui/mainview/lib/recording-preview.ts').read_text().replace('export ', ''), 'ts')
control_source = (root / 'ui/mainview/components/recording-card-controls.tsx').read_text()
control_source = re.sub(r'^import[\s\S]*?from ["\'][^"\']+["\']\n', '', control_source, flags=re.M).replace('export ', '')
controls = compile_ts(control_source, 'tsx')
controls = re.sub(r'\bjsx_[a-zA-Z0-9_]+', 'X.jsx', controls)
controls = re.sub(r'\bjsxs_[a-zA-Z0-9_]+', 'X.jsxs', controls)
controls = re.sub(r'\bFragment_[a-zA-Z0-9_]+', 'X.Fragment', controls)
control_bundle = ('var {RecordingCardControls,ResumeRecordingButton}=(()=>{'
    'const useState=z.useState,useEffect=z.useEffect,useRef=z.useRef,Button=Z,createPortal=ul.createPortal,getDaemonClient=y;'
    + preview_helpers + controls + 'return {RecordingCardControls,ResumeRecordingButton};})();')
assert s.count('function K8({s:e,filtering:t,onUsernameClick:n})') == 1
s = s.replace('function K8({s:e,filtering:t,onUsernameClick:n})',
    control_bundle + 'function K8(props){return X.jsx(RecordingCardControls,{s:props.s,children:X.jsx(PersonalOriginalJobCard,props)})}'
    + 'function PersonalOriginalJobCard({s:e,filtering:t,onUsernameClick:n})')
assert s.count('frozen:o||s||c||u') == 1
s = s.replace('frozen:o||s||c||u', 'frozen:o||s||c||u||e.stoppedByUser')

# Keep the stable platform username visible beside a broadcaster's nickname.
old = 'X.jsx(`p`,{className:`truncate text-xs text-muted-foreground`,children:wT(e.platform)})'
assert s.count(old) == 1
s = s.replace(old, 'X.jsxs(X.Fragment,{children:[X.jsxs(`p`,{className:`truncate text-xs text-muted-foreground`,title:e.username,children:[`ID: `,X.jsx(`bdi`,{children:e.username})]}),' + old + ']})')
old = 'cell:({row:e})=>{let t=e.original,n=jf(t);return X.jsxs(`div`,{className:`flex items-center gap-2`,children:[X.jsxs(ck,{className:t.record?``:`opacity-40`,children:[t.avatarUrl&&X.jsx(lk,{src:t.avatarUrl,alt:n}),X.jsx(uk,{children:Mf(n)})]}),X.jsx(`bdi`,{className:`min-w-0 overflow-hidden text-ellipsis whitespace-nowrap ${t.record?``:`text-muted-foreground`}`,title:n===t.username?void 0:t.username,children:n}),X.jsx(Jb,{tags:t.tags,onTagClick:i})]})}'
assert s.count(old) == 1, 'unexpected broadcaster identity cell'
new = 'cell:({row:_personalRow})=>{let t=_personalRow.original,n=jf(t);return X.jsxs(`div`,{className:`flex items-center gap-2`,children:[X.jsxs(ck,{className:t.record?``:`opacity-40`,children:[t.avatarUrl&&X.jsx(lk,{src:t.avatarUrl,alt:n}),X.jsx(uk,{children:Mf(n)})]}),X.jsxs(`div`,{className:`min-w-0`,children:[X.jsx(`bdi`,{className:`block min-w-0 overflow-hidden text-ellipsis whitespace-nowrap ${t.record?``:`text-muted-foreground`}`,title:n===t.username?void 0:t.username,children:n}),n!==t.username&&X.jsxs(`p`,{className:`truncate text-xs text-muted-foreground`,title:t.username,children:[`ID: `,X.jsx(`bdi`,{children:t.username})]})]}),X.jsx(ResumeRecordingButton,{s:t,disabled:e}),X.jsx(Jb,{tags:t.tags,onTagClick:i})]})}'
s = s.replace(old, new)
start_media = s.index('function S(e){let t=t=>new URL(t,e);')
end_media = s.index('var C=new Set', start_media)
urls = (root / 'ui/mainview/lib/daemon/media-urls.ts').read_text()
urls = re.sub(r'^import[^\n]+\n', '', urls, flags=re.M).replace('export ', '')
s = s[:start_media] + 'var S=(()=>{' + compile_ts(urls, 'ts') + 'return mediaUrls;})();' + s[end_media:]
old = 'mediaUrl:(e,t,n)=>M?.media(e,t,n)??``,previewTrackUrl:'
assert s.count(old) == 1
s = s.replace(old, 'recordingPreviewUrl:(p,u)=>M?.recordingPreview(p,u)??``,mediaUrl:(e,t,n)=>M?.media(e,t,n)??``,previewTrackUrl:')
old = 'finishRecording:e=>A.finishRecording(e),checkStreamer:'
assert s.count(old) == 1
s = s.replace(old, 'stopCurrentRecording:e=>A.stopCurrentRecording(e),resumeCurrentRecording:e=>A.resumeCurrentRecording(e),finishRecording:e=>A.finishRecording(e),checkStreamer:')

# Build the app's real stylesheet, including new option-panel/pager classes.
# The showcase entry uses the same UI and needs no native macOS SDK.
built = subprocess.run([bun, 'x', 'vite', 'build', '--config', 'tools/showcase/harness/vite.config.ts'],
    cwd=root, text=True, capture_output=True)
if built.returncode:
    print(built.stdout, built.stderr, file=sys.stderr)
    built.check_returncode()
css_candidates = list((root / 'tools/showcase/harness/dist/assets').glob('*.css'))
styles = [p for p in css_candidates if 'max-w-table' in p.read_text()]
assert len(styles) == 1, 'expected one main UI stylesheet'
combined_css = b'\n'.join(p.read_bytes() for p in css_candidates if p.name.startswith('App-')) + b'\n' + styles[0].read_bytes()
(asset.parent / 'index-fKuJTMgp.css').write_bytes(combined_css)
asset.write_text(s)
print('Applied card pagination and platform options to', asset)
