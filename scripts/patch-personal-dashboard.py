#!/usr/bin/env python3
"""Compile the source card component into the pinned v0.0.44 desktop UI.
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
aliases = '''const useState=z.useState,EXPAND_KEY=V8,isWriting=z8,
  Accordion=j8,AccordionItem=M8,AccordionTrigger=N8,AccordionContent=P8,
  Button=Z,Badge=On,TotalSpeed=B8,TriangleAlert=a3,JobCard=K8,platformDisplayName=wT;'''
start = s.index('function q8({streamers:')
end = s.index('var J8=y()', start)
s = s[:start] + 'var q8=(()=>{' + aliases + helpers + component + 'return JobCards;})();' + s[end:]
old = 'X.jsx(q8,{streamers:e,usernameFilter:ve,onUsernameClick:'
assert s.count(old) == 1
s = s.replace(old, 'X.jsx(q8,{streamers:e,usernameFilter:ve,platformFilter:ye,onPlatformChange:p=>be(`platform`,p===`all`?void 0:p),onUsernameClick:')
asset.write_text(s)
print('Applied source platform-card component to', asset)
