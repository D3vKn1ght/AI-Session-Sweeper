"""Exercise the real localhost service using a temporary home and Edge."""
import os,pathlib,tempfile,subprocess,time,uuid
from playwright.sync_api import sync_playwright,expect
with tempfile.TemporaryDirectory(ignore_cleanup_errors=True) as tmp, sync_playwright() as pw:
 home=pathlib.Path(tmp)
 env=dict(os.environ,USERPROFILE=tmp,HOME=tmp,PATH=tmp,APPDATA=tmp,XDG_CONFIG_HOME=tmp)
 for k in ('CLAUDE_CONFIG_DIR','CODEX_HOME','PI_CODING_AGENT_DIR','COPILOT_HOME'):env.pop(k,None)
 path=home/'.claude/projects/demo'/f'{uuid.uuid4()}.jsonl'
 path.parent.mkdir(parents=True)
 path.write_text('example')
 os.utime(path,(time.time()-4000,)*2)
 binary='aisweep.exe' if os.name=='nt' else 'aisweep'
 proc=subprocess.Popen([str(pathlib.Path(binary).resolve()),'-web','-no-open'],env=env,cwd=tmp,stdout=subprocess.PIPE)
 try:
  proc.stdout.readline()
  url=proc.stdout.readline().strip().decode()
  browser=pw.chromium.launch(channel='msedge' if os.name=='nt' else None)
  page=browser.new_page(viewport={'width':1080,'height':730})
  page.set_default_timeout(6000)
  page.on("pageerror",lambda e: print(e))
  page.goto(url)
  expect(page.locator("#count")).to_have_text("1")
  assert '#' not in page.url
  page.click('td:nth-child(3)')
  page.get_by_text('example',exact=False).first.wait_for()
  assert 'example' in page.locator('#detail').inner_text()
  page.click('#cancel')
  page.check('#all')
  page.click('#remove')
  page.click('#yes')
  expect(page.locator("#count")).to_have_text("0")
  assert not path.exists()
  page.click('#vault')
  page.click('.entry button')
  page.click('#yes')
  expect(page.locator("#scan")).to_be_enabled()
  assert path.read_text()=='example'
  page.click('#sessions')
  page.wait_for_selector('#rows tr')
  page.click('#lang')
  page.wait_for_selector('#rows tr')
  assert page.locator('#title').inner_text()=='Sessions'
  before=list((home/'.aisweep/backups').iterdir())
  page.check('#all')
  page.click('#purge')
  expect(page.locator('#detail')).to_contain_text('No backup')
  page.click('#cancel')
  assert path.exists()
  page.click('#purge')
  page.click('#yes')
  expect(page.locator('#count')).to_have_text('0')
  assert not path.exists() and before==list((home/'.aisweep/backups').iterdir())
  browser.close()
  print("Web restore OK")
 finally:
  proc.terminate()
  proc.wait()
