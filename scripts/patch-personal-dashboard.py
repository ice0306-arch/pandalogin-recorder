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
