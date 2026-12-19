"""Run with Python 3, PyYAML and jsonschema 4. Does not execute manifest content."""
from pathlib import Path
import json, yaml
from jsonschema import Draft202012Validator as Validator
root=Path(__file__).parent
validators={}
for f in sorted((root/'schemas').glob('*.json')):
    s=json.loads(f.read_text())
    Validator.check_schema(s)
    validators[s['title']]=Validator(s)
seen=set()
files=list((root/'examples').glob('*.yaml'))
for f in files:
    v=yaml.safe_load(f.read_text())
    k=f.name.split('.')[0]
    validators[k].validate(v)
    seen.add(k)
    for invalid in [dict(v,kind='Unknown'),dict(v,spec={**v['spec'],'typo':True}),dict(v,apiVersion='factory/bad')]:
        if validators[k].is_valid(invalid): raise ValueError(f)
if seen != set(validators): raise ValueError('Missing example')
for k,changes in [('Provider',{'auth':'secret-ref'}),('Worker',{'concurrency':0}),('Execution',{'routes':[{'role':'engineer'}]})]:
    v=yaml.safe_load((root/'examples'/f'{k}.yaml').read_text())
    v['spec'].update(changes)
    if validators[k].is_valid(v): raise ValueError(k)
print(f'{len(seen)} schemas, {len(files)} examples, {3*len(files)+3} negative checks passed')
import copy
p=yaml.safe_load((root/'examples/SecurityPolicy.thingstead.yaml').read_text())
for path,value in [('untrusted.credentials','personal-token'),('untrusted.isolation','worktree'),('untrusted.maxMinutes',0),('approvedWork.domains',['example.org']),('extensions.requireDigest',False),('gates.production.minimumApprovers',0),('gates.production.decision','allow'),('audit.recordRawPrompts',True)]:
    v=copy.deepcopy(p['spec'])
    target=v
    *keys,last=path.split('.')
    for key in keys: target=target[key]
    target[last]=value
    if validators['SecurityPolicy'].is_valid(dict(p,spec=v)): raise ValueError(path)
print('8 additional security rejection checks passed')
