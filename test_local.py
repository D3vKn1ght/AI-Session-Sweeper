"""Linux: verify the real binary without a display."""
from pathlib import Path
import os, subprocess, tempfile, urllib.request, json, uuid, time
with tempfile.TemporaryDirectory() as tmp:
 path=Path(tmp)/'.claude/projects/demo'/(str(uuid.uuid4())+'.jsonl')
 path.parent.mkdir(parents=True)
 path.write_text('hello')
 os.utime(path,(time.time()-3900,)*2)
 p=subprocess.Popen([str(Path('aisweep').resolve()),'-web','-no-open'],env={'HOME':tmp,'PATH':tmp},stdout=subprocess.PIPE)
 try:
  p.stdout.readline()
  addr,key=p.stdout.readline().strip().decode().split('/#')
  assert b'AISweep' in urllib.request.urlopen(addr).read()
  def call(action,**args):
   req=urllib.request.Request(addr+'/api',json.dumps(dict(Action=action,**args)).encode(),headers={'Content-Type':'application/json','Origin':addr,'Authorization':'Bearer '+key})
   return json.load(urllib.request.urlopen(req))
  res=call('Scan')
  assert len(res['Rows'])==1
  name=call('Apply',Revision=res['Revision'],Name='delete',Indices=[0])
  assert not path.exists()
  call('Restore',Name=name)
  assert path.read_text()=='hello'
  before=list((Path(tmp)/'.aisweep/backups').iterdir())
  call('Apply',Revision=call('Scan')['Revision'],Name='purge',Indices=[0])
  assert not path.exists() and before==list((Path(tmp)/'.aisweep/backups').iterdir())
  print('Linux web OK')
 finally:
  p.terminate()
  p.wait()
