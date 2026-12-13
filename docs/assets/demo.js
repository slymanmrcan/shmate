// All terminal data is local to the demo. Never run commands or send input anywhere.
const byId = id => document.getElementById(id)
const entry = byId('entry')
const historyBox = byId('history')
const initialHistory = historyBox.cloneNode(true)
const panels = [...document.querySelectorAll('[data-panel]')]
const drawers = ['ports', 'disk', 'commands']
const folders = {
  '~/api': ['src/', 'logs/', 'Dockerfile', 'go.mod', 'README.md'],
  '~/api/src': ['main.go', 'server.go', 'server_test.go'],
  '~/api/logs': ['access.log', 'error.log'],
  '~': ['api/', '.profile']
}

function setFolder(path) {
  byId('cwd').textContent = path
  byId('path').textContent = path
  byId('listing').replaceChildren(...folders[path].map(name => {
    const row = document.createElement('div')
    if (name.endsWith('/')) row.className = 'folder'
    row.textContent = name
    return row
  }))
}

function syncPanels() {
  byId('drawer').hidden = drawers.every(name => byId(name).hidden)
  byId('side').hidden = byId('files').hidden && byId('system').hidden
  for (const button of panels) {
    button.setAttribute('aria-pressed', !byId(button.dataset.panel).hidden)
  }
  byId('shell').scrollTop = byId('shell').scrollHeight
}

for (const button of panels) {
  button.addEventListener('click', () => {
    const name = button.dataset.panel
    const open = byId(name).hidden
    if (drawers.includes(name)) drawers.forEach(id => { byId(id).hidden = true })
    byId(name).hidden = !open
    syncPanels()
  })
}

function setReadOnly(active) {
  byId('mode').setAttribute('aria-checked', active)
  byId('shell').hidden = active
  byId('prod').hidden = !active
  setFolder(active ? '~/api' : cwd)
  syncPanels()
}
let cwd = '~/api'
byId('mode').onclick = () => setReadOnly(!byId('shell').hidden)

function cursor() {
  entry.parentElement.style.setProperty('--length', entry.value.length)
}
entry.oninput = cursor
cursor()

byId('reset').onclick = () => {
  cwd = '~/api'
  historyBox.replaceChildren(...initialHistory.cloneNode(true).childNodes)
  entry.value = entry.defaultValue
  cursor()
  panels.forEach(button => {
    byId(button.dataset.panel).hidden = ['disk', 'commands'].includes(button.dataset.panel)
  })
  setReadOnly(false)
}

byId('try').onclick = () => {
  setReadOnly(false)
  entry.focus({preventScroll:true})
  entry.select()
}

let prefix
byId('demo').addEventListener('keydown', event => {
  if (event.ctrlKey && event.key === 'g') {
    event.preventDefault()
    clearTimeout(prefix)
    prefix = setTimeout(() => { prefix = null }, 2000)
  } else if (prefix) {
    clearTimeout(prefix)
    prefix = null
    if (/^[1-5]$/.test(event.key)) {
      event.preventDefault()
      panels[Number(event.key) - 1].click()
    }
  }
})

function simulate(command) {
  switch (command) {
    case 'help': return 'Try ls, pwd, cd src, cd .., git status -sb, curl localhost:8080/health or clear.'
    case 'pwd': return cwd.replace('~', '/home/dev')
    case 'ls': case 'ls -la': return folders[cwd].join('  ')
    case 'git status': case 'git status -sb': return '## main...origin/main\n M src/server.go'
    case 'curl localhost:8080/health': case 'curl http://localhost:8080/health': return '{"status":"ok"}'
    case 'whoami': return 'dev'
    case 'clear': historyBox.replaceChildren(); return ''
    case '': return ''
  }
  if (/^cd( |$)/.test(command)) {
    const arg = command.slice(2).trim().replace(/\/$/, '')
    const path = arg === '..' ? cwd.slice(0, cwd.lastIndexOf('/')) || '~' :
      (!arg || arg.startsWith('~')) ? arg || '~' : cwd + '/' + arg
    if (!Object.hasOwn(folders, path)) return 'Directory not in this demo. Try ls.'
    cwd = path
    setFolder(cwd)
    return ''
  }
  return 'Sample shell only. Type help for demo commands.'
}

byId('command').onsubmit = event => {
  event.preventDefault()
  const line = document.createElement('div')
  line.textContent = 'dev@web-01 ' + cwd + ' ❯ ' + entry.value
  historyBox.append(line)
  const output = simulate(entry.value.trim())
  if (output) line.append('\n' + output)
  if (historyBox.childElementCount > 20) historyBox.firstElementChild.remove()
  entry.value = ''
  cursor()
  byId('shell').scrollTop = byId('shell').scrollHeight
}

document.querySelectorAll('.copy').forEach(button => {
  button.onclick = async () => {
    const code = button.previousElementSibling
    try {
      await navigator.clipboard.writeText(code.textContent)
      button.textContent = 'Copied!'
    } catch {
      window.getSelection().selectAllChildren(code)
      button.textContent = 'Selected'
    }
    setTimeout(() => { button.textContent = 'Copy' }, 1800)
  }
})
