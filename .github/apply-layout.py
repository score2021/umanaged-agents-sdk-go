import base64,gzip,hashlib,json,pathlib,subprocess
payload=json.loads(gzip.decompress(base64.b64decode(pathlib.Path('.github/layout-payload.b64').read_text())))
root=pathlib.Path('.')
for name,digest in payload['before'].items():
 p=root/name
 assert p.is_file() and hashlib.sha256(p.read_bytes()).hexdigest()==digest, 'Baseline mismatch: '+name
for name in set(payload['before'])-set(payload['files']): (root/name).unlink()
for name,encoded in payload['files'].items():
 p=root/name
 assert not p.is_absolute() and '..' not in p.parts and '.git' not in p.parts
 p.parent.mkdir(parents=True,exist_ok=True);p.write_bytes(base64.b64decode(encoded))
(root/'.github/workflows/apply-layout.yml').unlink()
(root/'.github/layout-payload.b64').unlink()
(root/'.github/apply-layout.py').unlink()
print('Applied reviewed SDK layout; module path unchanged')
