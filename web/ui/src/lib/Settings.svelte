<script>
  import { app, api, act, loadTargets, avatar, KIND_LABEL, toast, target, accountLabel } from './state.svelte.js'
  import { tzShort } from './time.js'
  import TargetPicker from './TargetPicker.svelte'
  import Platform from './Platform.svelte'

  let tab = $state('general')
  let s = $state({ ...app.settings })
  let q = $state('')
  let kind = $state('')
  let onlyAllowed = $state(false)
  let refreshing = $state(false)
  let editSet = $state(null)

  const ZONES = ['America/Los_Angeles', 'America/Denver', 'America/Chicago', 'America/New_York', 'Europe/London', 'Asia/Dubai', 'Asia/Karachi', 'Asia/Kolkata', 'UTC']
  const COLORS = ['#1673E6', '#2DB34E', '#E5A50A', '#7C6BF0', '#0E8C8C', '#C2557A', '#E0475B', '#0E2A47', '#8A6A3B', '#667781']

  const dirty = $derived(Object.keys(s).some((k) => s[k] !== app.settings[k]))
  async function saveSettings() {
    const changed = Object.fromEntries(Object.entries(s).filter(([k, v]) => v !== app.settings[k] && k in app.settings))
    await act(api('PUT', '/api/settings', changed))
    s = { ...app.settings }
  }
  async function toggleSafe() {
    await act(api('PUT', '/api/settings', { safe_mode: app.settings.safe_mode === '1' ? '0' : '1' }))
    s = { ...app.settings }
  }
  async function refreshTargets() {
    refreshing = true
    try { app.targets = await api('POST', '/api/targets/refresh'); toast(`Loaded ${app.targets.length} groups and channels`) }
    catch (e) { toast(e.message) } finally { refreshing = false }
  }
  async function patchTarget(t, body) {
    await act(api('PATCH', `/api/targets/${encodeURIComponent(t.jid)}`, body))
    await loadTargets()
  }
  async function saveNamed(kindName, item) {
    const path = kindName === 'tag' ? '/api/tags' : '/api/clients'
    if (!item.name.trim()) return
    await act(item.id ? api('PUT', `${path}/${item.id}`, item) : api('POST', path, item))
  }
  async function delNamed(kindName, item) {
    await act(api('DELETE', `${kindName === 'tag' ? '/api/tags' : '/api/clients'}/${item.id}`))
  }
  let newTag = $state({ name: '', color: COLORS[5] })
  let newClient = $state({ name: '', color: COLORS[3] })

  async function saveSet() {
    const b = { name: editSet.name, client_id: editSet.client_id || null, jids: editSet.jids }
    await act(editSet.id ? api('PUT', `/api/sets/${editSet.id}`, b) : api('POST', '/api/sets', b))
    editSet = null
  }

  // Sortable columns. Click a heading to sort; click again to flip.
  let sortBy = $state('default')
  let sortDir = $state(1)
  const KORDER = ['self', 'status', 'announce', 'channel', 'group', 'community']
  const clientName = (t) => app.clients.find((c) => c.id === t.client_id)?.name || '\uffff'
  const SORTS = {
    default: (a, b) => KORDER.indexOf(a.kind) - KORDER.indexOf(b.kind) || a.name.localeCompare(b.name),
    starred: (a, b) => b.starred - a.starred || a.name.localeCompare(b.name),
    name: (a, b) => a.name.localeCompare(b.name, undefined, { sensitivity: 'base', numeric: true }),
    kind: (a, b) => KORDER.indexOf(a.kind) - KORDER.indexOf(b.kind) || a.name.localeCompare(b.name),
    members: (a, b) => b.members - a.members || a.name.localeCompare(b.name),
    client: (a, b) => clientName(a).localeCompare(clientName(b)) || a.name.localeCompare(b.name),
    allowed: (a, b) => b.allowed - a.allowed || b.can_send - a.can_send || a.name.localeCompare(b.name),
  }
  function sort(col) {
    if (sortBy === col) sortDir = -sortDir
    else { sortBy = col; sortDir = 1 }
  }
  const arrow = (col) => (sortBy === col ? (sortDir === 1 ? '↓' : '↑') : '')
  const rows = $derived.by(() => {
    const ql = q.trim().toLowerCase()
    const cmp = SORTS[sortBy]
    return app.targets
      .filter((t) => !t.gone && (!kind || t.kind === kind) && (!onlyAllowed || t.allowed) && (!ql || t.name.toLowerCase().includes(ql)))
      .sort((a, b) => cmp(a, b) * sortDir)
      .slice(0, 400)
  })
  // Telegram account
  let tg = $state(null)
  let tgPw = $state('')
  let tgBusy = $state(false)
  let tgTimer
  async function loadTG() {
    try { tg = await api('GET', '/api/telegram') } catch (e) { tg = { status: 'error', error: e.message } }
    clearTimeout(tgTimer)
    if (tab === 'accounts' && tg && ['qr', 'password', 'starting'].includes(tg.status)) tgTimer = setTimeout(loadTG, 1500)
    if (tg?.status === 'ready') loadTargets()
  }
  $effect(() => { if (tab === 'accounts' || tab === 'general') loadTG(); return () => clearTimeout(tgTimer) })
  async function tgLogin() { tgBusy = true; try { tg = await api('POST', '/api/telegram/login'); loadTG() } catch (e) { toast(e.message) } finally { tgBusy = false } }
  async function tgSendPw() { tgBusy = true; try { tg = await api('POST', '/api/telegram/password', { password: tgPw }); tgPw = ''; loadTG() } catch (e) { toast(e.message) } finally { tgBusy = false } }
  async function tgLogout() { await act(api('POST', '/api/telegram/logout'), 'Logged out of Telegram'); loadTG() }
  async function tgRefresh() { tgBusy = true; try { tg = await api('POST', '/api/telegram/refresh'); await loadTargets(); toast('Telegram chats refreshed') } catch (e) { toast(e.message) } finally { tgBusy = false } }
  async function tgTest() { try { await api('POST', '/api/test', { platform: 'telegram', caption: '*Townsquare* test: this went to your Saved Messages only.' }); toast('Sent a test to your Telegram Saved Messages') } catch (e) { toast(e.message) } }

  const ago = (t) => {
    const m = Math.round((Date.now() / 1000 - t) / 60)
    return m < 1 ? 'just now' : m < 60 ? `${m} min ago` : m < 1440 ? `${Math.round(m / 60)} h ago` : `${Math.round(m / 1440)} days ago`
  }
  const when = (t) => new Date(t * 1000).toLocaleString([], { weekday: 'short', hour: 'numeric', minute: '2-digit' })
  async function waTest() { try { await api('POST', '/api/test', { platform: 'whatsapp', caption: '*Townsquare* test: this went to your own chat only.' }); toast('Sent a test to Message yourself') } catch (e) { toast(e.message) } }

  // WhatsApp linking
  let wa = $state(null)
  let waPhone = $state('')
  let waBusy = $state(false)
  let waSure = $state(false)
  let waTimer
  async function loadWA() {
    try { wa = await api('GET', '/api/whatsapp') } catch { wa = null }
    clearTimeout(waTimer)
    const st = wa?.link?.state
    if (tab === 'accounts' && wa && !wa.linked && (st === 'waiting' || st === 'code')) waTimer = setTimeout(loadWA, 1500)
    if ((tab === 'accounts' || tab === 'general') && wa?.linked && !wa.connected) waTimer = setTimeout(loadWA, 3000)
  }
  // Countdown while linking: when the QR code changes and when linking closes.
  let now = $state(Date.now() / 1000)
  $effect(() => { const ls = wa?.link?.state; if (ls !== 'code' && ls !== 'waiting') return; const t = setInterval(() => (now = Date.now() / 1000), 1000); return () => clearInterval(t) })
  const mmss = (sec) => { sec = Math.max(0, Math.round(sec)); return `${Math.floor(sec / 60)}:${String(sec % 60).padStart(2, '0')}` }
  async function waLink() { waBusy = true; try { wa = await api('POST', '/api/whatsapp/link', { phone: waPhone }); loadWA() } catch (e) { toast(e.message) } finally { waBusy = false } }
  let chName = $state('')
  async function createChannel() { try { const r = await api('POST', '/api/whatsapp/channels', { name: chName }); chName = ''; toast(`Created ${r.name}. Allow it in Groups & safety to post there.`); setTimeout(loadTargets, 3000) } catch (e) { toast(e.message) } }
  async function waLogout() { waSure = false; try { wa = await api('POST', '/api/whatsapp/logout'); toast('WhatsApp unlinked') } catch (e) { toast(e.message) } }

  // Updates, start at login, quit
  let upd = $state(null)
  let auto = $state(null)
  let updBusy = $state('')
  async function loadUpd() {
    try { upd = await api('GET', '/api/update') } catch { upd = null }
    try { auto = await api('GET', '/api/autostart') } catch { auto = null }
  }
  $effect(() => { if (tab === 'general' || tab === 'accounts') loadWA(); if (tab === 'general') loadUpd(); return () => clearTimeout(waTimer) })
  async function checkUpd() { updBusy = 'check'; try { upd = await api('POST', '/api/update/check') } catch (e) { toast(e.message) } finally { updBusy = '' } }
  let ffm = $state(null)
  let ffmBusy = $state('')
  async function testFF() { ffmBusy = ffmBusy || 'test'; try { ffm = await api('GET', '/api/ffmpeg') } catch (e) { toast(e.message) } finally { if (ffmBusy === 'test') ffmBusy = '' } }
  async function getFF() { ffmBusy = 'get'; try { ffm = await api('POST', '/api/ffmpeg/install') } catch (e) { toast(e.message); testFF() } finally { ffmBusy = '' } }
  $effect(() => { if (tab === 'general') testFF() })
  $effect(() => { if (tab !== 'general' || ffm?.install?.state !== 'downloading' || ffmBusy === 'get') return; const t = setTimeout(testFF, 3000); return () => clearTimeout(t) })
  async function installUpd(force = false) {
    updBusy = 'install'
    try {
      const r = await api('POST', '/api/update/install', { force })
      if (r.up_to_date) { toast('Already up to date'); updBusy = ''; return }
      toast(`Updating to ${r.version}. Townsquare restarts in a few seconds.`)
      const want = r.version
      for (let i = 0; i < 60; i++) {
        await new Promise((ok) => setTimeout(ok, 2000))
        try { const u = await api('GET', '/api/update'); if (u.current === want) { location.reload(); return } } catch {}
      }
      toast('The update is taking longer than expected. Reload the page in a minute.')
    } catch (e) {
      if (/due within|being sent/.test(e.message)) { toast(e.message); updBusy = 'busy' } else { toast(e.message); updBusy = '' }
      return
    }
    updBusy = ''
  }
  async function setAlert(on) { await act(api('PUT', '/api/settings', { alert_unlink: on ? '1' : '0' }), on ? 'You’ll get a Telegram message if WhatsApp unlinks' : 'Unlink alerts off') }
  async function setAutoUpd(on) { await act(api('PUT', '/api/settings', { auto_update: on ? '1' : '0' })); loadUpd() }
  async function setLogin(on) { try { auto = await api('PUT', '/api/autostart', { enabled: on }); toast(on ? 'Townsquare will start when you log in' : 'Townsquare won’t start at login') } catch (e) { toast(e.message) } }
  async function quitApp() { try { await api('POST', '/api/quit'); document.body.innerHTML = '<p style="font:16px system-ui;padding:40px">Townsquare stopped. Open the app again to restart it.</p>' } catch (e) { toast(e.message) } }

  // More accounts (optional): a second WhatsApp number or Telegram account.
  let accts = $state([])
  let adding = $state('') // '', 'whatsapp', 'telegram'
  let newLabel = $state('')
  let newPhone = $state('')
  let acctBusy = $state(false)
  let acctPw = $state('')
  let removing = $state(0)
  let acctTimer
  const extras = $derived(accts.filter((a) => a.id > 0))
  const linking = $derived(extras.find((a) => !a.linked))
  async function loadAccts() {
    try { accts = await api('GET', '/api/accounts'); app.accounts = accts } catch { accts = [] }
    clearTimeout(acctTimer)
    if (tab === 'accounts' && extras.some((a) => !a.linked || !a.connected)) acctTimer = setTimeout(loadAccts, 2000)
  }
  $effect(() => { if (tab === 'accounts') loadAccts(); return () => clearTimeout(acctTimer) })
  async function addAcct() {
    acctBusy = true
    try { await api('POST', '/api/accounts', { platform: adding, label: newLabel.trim(), phone: newPhone }); adding = ''; newLabel = ''; newPhone = ''; await loadAccts() }
    catch (e) { toast(e.message) } finally { acctBusy = false }
  }
  async function acctAction(a, path, body) {
    acctBusy = true
    try { await api('POST', `/api/accounts/${a.id}/${path}`, body || {}); await loadAccts(); if (path === 'refresh') { await loadTargets(); toast(`Loaded ${a.label}'s chats`) } }
    catch (e) { toast(e.message) } finally { acctBusy = false }
  }
  async function renameAcct(a, label) { if (!label.trim() || label === a.label) return; try { await api('PATCH', `/api/accounts/${a.id}`, { label }); await loadAccts(); await loadTargets() } catch (e) { toast(e.message) } }
  async function removeAcct(a) { removing = 0; try { await api('DELETE', `/api/accounts/${a.id}`); toast(`Removed ${a.label}`); await loadAccts(); await loadTargets() } catch (e) { toast(e.message) } }

  // Telegram app id
  let tgApp = $state({ api_id: '', api_hash: '' })
  let tgOwn = $state(false)
  async function tgAppDone(r) {
    if (r?.restarting) { toast('Restarting Telegram with the new app ID…'); tg = { ...tg, status: 'starting' }; setTimeout(loadTG, 5000) }
    else { tg = r; loadTG() }
    tgOwn = false
  }
  async function tgSaveApp() { tgBusy = true; try { await tgAppDone(await api('POST', '/api/telegram/app', tgApp)) } catch (e) { toast(e.message) } finally { tgBusy = false } }
  let botTok = $state('')
  async function saveBot() { try { const r = await api('PUT', '/api/telegram/bot', { token: botTok }); botTok = ''; toast(r.restart_needed ? 'Saved. Restart Townsquare (Settings → Access) to use it.' : 'Bot connected'); loadTG() } catch (e) { toast(e.message) } }
  async function removeBot() { try { await api('DELETE', '/api/telegram/bot'); toast('Bot token removed'); loadTG() } catch (e) { toast(e.message) } }
  async function tgResetApp() { tgBusy = true; try { await tgAppDone(await api('DELETE', '/api/telegram/app')) } catch (e) { toast(e.message) } finally { tgBusy = false } }

  // API keys
  let keys = $state([])
  let newKey = $state({ name: '', scope: 'write' })
  let secret = $state(null)
  async function loadKeys() { keys = await api('GET', '/api/keys') }
  let sessions = $state([])
  async function loadSessions() { try { sessions = await api('GET', '/api/sessions') } catch { sessions = [] } }
  $effect(() => { if (tab === 'api') { loadKeys(); loadSessions(); loadCfg() } })
  // Server address, restart, sign-in links
  let cfg = $state(null)
  let cfgEdit = $state({ listen: '', tailscale: '' })
  let link = $state('')
  async function loadCfg() { try { cfg = await api('GET', '/api/config'); cfgEdit = { listen: cfg.listen, tailscale: cfg.tailscale } } catch { cfg = null } }
  async function saveCfg() { try { cfg = await api('PATCH', '/api/config', cfgEdit); toast('Saved. Restart Townsquare to use it.') } catch (e) { toast(e.message) } }
  async function restartNow(force = false) {
    try {
      await api('POST', '/api/restart', { force })
      toast('Restarting… the page reconnects on its own.')
    } catch (e) {
      if (/due within|being sent/.test(e.message)) toast(e.message, [{ label: 'Restart anyway', run: () => restartNow(true) }], 8000)
      else toast(e.message)
    }
  }
  async function makeLink() { try { link = (await api('POST', '/api/login-link', {})).link; await navigator.clipboard?.writeText(link).catch(() => {}); toast('Sign-in link copied. It works once, for 15 minutes.') } catch (e) { toast(e.message) } }
  async function signOut(d) {
    if (d.current) { await api('POST', '/api/auth/logout'); location.reload(); return }
    await api('DELETE', `/api/sessions/${d.id}`); toast('Signed out that device'); loadSessions()
  }
  function deviceName(ua) {
    const os = /iPhone/.test(ua) ? 'iPhone' : /iPad/.test(ua) ? 'iPad' : /Android/.test(ua) ? 'Android' : /Mac OS X/.test(ua) ? 'Mac' : /Windows/.test(ua) ? 'Windows' : /Linux/.test(ua) ? 'Linux' : 'Device'
    const br = /Edg\//.test(ua) ? 'Edge' : /Chrome\//.test(ua) ? 'Chrome' : /Firefox\//.test(ua) ? 'Firefox' : /Safari\//.test(ua) ? 'Safari' : ''
    return br ? `${br} on ${os}` : os
  }
  async function createKey() {
    try {
      const r = await api('POST', '/api/keys', newKey)
      secret = { name: r.key.name, value: r.secret }
      newKey = { name: '', scope: 'write' }
      loadKeys()
    } catch (e) { toast(e.message) }
  }
  async function revokeKey(k) {
    try { await api('DELETE', `/api/keys/${k.id}`); toast(`Revoked ${k.name}`); loadKeys() } catch (e) { toast(e.message) }
  }
  const base = location.origin + '/api/v1'
  const allowedCount = $derived(app.targets.filter((t) => t.allowed).length)
</script>

<svelte:window onkeydown={(e) => e.key === 'Escape' && !editSet && (app.showSettings = false)} />
<div class="scrim" onclick={() => (app.showSettings = false)} role="presentation"></div>
<div class="modal" role="dialog" aria-label="Settings">
  <nav>
    <b class="display">Settings</b>
    {#each [['general', 'General'], ['groups', 'Groups & safety'], ['clients', 'Clients'], ['tags', 'Tags'], ['sets', 'Group sets'], ['accounts', 'Accounts'], ['api', 'Access']] as [k, l]}
      <button class:on={tab === k} onclick={() => (tab = k)}>{l}</button>
    {/each}
    <span style="flex:1"></span>
    <button onclick={() => (app.showSettings = false)}>Close</button>
  </nav>
  <div class="pane">
    {#if tab === 'general'}
      <h3>Accounts</h3>
      <div class="accts">
        <div class="st"><span class="dot" class:on={app.connected}></span><b>WhatsApp</b>
          <span>{wa?.linked ? (app.connected ? `connected as +${wa.number}` : 'linked, not connected right now') : 'not linked'}{wa?.chats ? ` · ${wa.chats} chat${wa.chats === 1 ? '' : 's'}` : ''}{wa?.last_sync ? ` · loaded ${ago(wa.last_sync)}` : ''}</span></div>
        <div class="st"><span class="dot" class:on={tg?.status === 'ready'}></span><b>Telegram</b>
          <span>{tg?.status === 'ready' ? `logged in as ${tg.user}${tg.username ? ' (@' + tg.username + ')' : ''}` : tg?.configured ? 'not logged in' : 'not set up'}{tg?.chats ? ` · ${tg.chats} chat${tg.chats === 1 ? '' : 's'}` : ''}{tg?.last_sync ? ` · loaded ${ago(tg.last_sync)}` : ''}</span></div>
        {#if tg?.bot}<div class="st"><span class="dot on"></span><b>Telegram bot</b><span>@{tg.bot.username} · {tg.bot.chats} chats</span></div>{/if}
        <button class="lnk" onclick={() => (tab = 'accounts')}>Manage accounts →</button>
      </div>
      <p class="muted">Sent today: {app.sentToday}. Posts can mix WhatsApp and Telegram chats; each one goes out in its own app.</p>

      <h3>Townsquare</h3>
      <p class="st">Version {upd?.current || app.version || 'dev'}
        {#if upd && !upd.dev && !app.demo && (upd.staged || upd.available || (upd.checked_at && !upd.error))}
          · {#if upd.staged}<b>{upd.staged}</b> is downloaded and starts soon{:else if upd.available}<b>{upd.latest}</b> is available{#if upd.notes} (<a href={upd.notes} target="_blank" rel="noreferrer">what's new</a>){/if}{:else}up to date{/if}
        {:else if upd?.dev && upd.latest && upd.available}
          · release {upd.latest} is out (this copy is built from source)
        {/if}
        · <a href="/api/v1/docs" target="_blank" rel="noreferrer">API docs</a>
      </p>
      {#if upd?.error}<p class="err">Couldn't check for updates: {upd.error}</p>{/if}
      {#if upd && !app.demo}
        <div class="row">
          <button class="btn" onclick={checkUpd} disabled={!!updBusy}>{updBusy === 'check' ? 'Checking…' : 'Check for updates'}</button>
          {#if !upd.dev && (upd.available || upd.staged)}
            {#if updBusy === 'busy'}<button class="btn pri" onclick={() => installUpd(true)}>Update anyway</button>
            {:else}<button class="btn pri" onclick={() => installUpd()} disabled={!!updBusy}>{updBusy === 'install' ? 'Updating…' : 'Update now'}</button>{/if}
          {/if}
          {#if !upd.dev}<label class="ck"><input type="checkbox" checked={upd.auto} onchange={(e) => setAutoUpd(e.target.checked)} /> Install updates automatically</label>{/if}
          {#if auto?.supported}<label class="ck"><input type="checkbox" checked={auto.enabled} onchange={(e) => setLogin(e.target.checked)} /> Start when I log in</label>{/if}
          {#if auto?.app_mode}<span style="flex:1"></span><button class="btn" onclick={quitApp}>Quit Townsquare</button>{/if}
        </div>
        <p class="muted">Automatic updates are checked every 6 hours, signed and verified, and installed only when no post is due within 15 minutes{#if (upd.staged || upd.available) && upd.auto && upd.install_at} (next chance: {new Date(upd.install_at * 1000).toLocaleTimeString([], { hour: 'numeric', minute: '2-digit' })}){/if}.{#if upd.dev} This copy was built from source, so update it with git pull and a rebuild.{/if}</p>
      {/if}
      <div class="accts">
        <div class="st"><span class="dot" class:on={ffm?.ok}></span><b>Photos and video</b>
          <span>{#if !ffm}testing ffmpeg…{:else if ffm.ok}ffmpeg {ffm.version} works ({ffm.bundled ? 'downloaded by Townsquare' : 'from this computer'}){#if ffm.install?.state === 'downloading' && !ffm.bundled} · getting Townsquare's own copy…{/if}{:else}ffmpeg problem, videos and voice notes will fail{/if}</span>
          <button class="lnk" onclick={testFF} disabled={!!ffmBusy}>{ffmBusy === 'test' ? 'Testing…' : 'Test again'}</button>
          {#if ffm?.install?.available && !ffm.bundled && ffm.install.state !== 'downloading'}<button class="lnk" onclick={getFF} disabled={!!ffmBusy}>{ffmBusy === 'get' ? 'Downloading…' : 'Download ffmpeg'}</button>{/if}</div>
      </div>
      {#if ffm && !ffm.ok}<p class="err">{ffm.error}{ffm.path ? ` (${ffm.path})` : ''}. {ffm.install?.available ? 'Use Download ffmpeg to get Townsquare’s own copy.' : 'Install or repair ffmpeg on this computer.'}</p>{/if}
      {#if ffm?.install?.state === 'failed' && ffm.install.error}<p class="err">Couldn’t download ffmpeg: {ffm.install.error}</p>{/if}

      <h3>Safe mode</h3>
      <div class="safe" class:on={app.settings.safe_mode === '1'}>
        <div><b>{app.settings.safe_mode === '1' ? 'On' : 'Off'}</b>: {app.settings.safe_mode === '1' ? `only the ${allowedCount} allowlisted chats receive anything. Everything else is held back and shown as “Held”.` : 'scheduled posts go to every chosen group.'}</div>
        <button class="btn {app.settings.safe_mode === '1' ? '' : 'pri'}" onclick={toggleSafe}>{app.settings.safe_mode === '1' ? 'Turn off' : 'Turn on'}</button>
      </div>

      <h3>Time zone</h3>
      <div class="row">
        <select class="inp" bind:value={s.timezone} style="max-width:260px">
          {#each [...new Set([s.timezone, ...ZONES])] as z}<option value={z}>{z.replace('_', ' ')} ({tzShort(z)})</option>{/each}
        </select>
        <span class="muted">The calendar shows this zone. Each post keeps the zone it was scheduled in.</span>
      </div>

      <h3>Pacing</h3>
      <div class="grid">
        <label>Gap between chats<span><input class="inp" type="number" min="0" bind:value={s.gap_min} /> to <input class="inp" type="number" min="0" bind:value={s.gap_max} /> sec</span></label>
        <label>Daily limit<span><input class="inp" type="number" min="1" bind:value={s.daily_cap} /> sends</span></label>
        <label>Quiet hours<span><input class="inp" type="time" bind:value={s.quiet_start} /> to <input class="inp" type="time" bind:value={s.quiet_end} /></span></label>
        <label>Late-send grace<span><input class="inp" type="number" min="1" bind:value={s.grace_min} /> min</span></label>
      </div>
      <p class="muted">If Townsquare or WhatsApp is offline at send time, it still sends within the grace window, then marks the send as missed instead of posting late.</p>

      <h3>Undo send</h3>
      <div class="row">
        <span class="qseg" role="radiogroup" aria-label="Undo send pause">
          {#each [['0', 'Off'], ['30', '30 sec'], ['60', '1 min'], ['120', '2 min'], ['300', '5 min']] as [v, l]}
            <button class:on={(app.settings.send_delay || '0') === v} onclick={async () => { await act(api('PUT', '/api/settings', { send_delay: v }), v === '0' ? 'Undo send off' : `Posts wait ${l} before going out`); s = { ...app.settings } }}>{l}</button>
          {/each}
        </span>
      </div>
      <p class="muted">Each post waits this long after its time before it goes out. A bar at the top shows what's about to send, with a Cancel button, so a mistake never reaches anyone. Telegram posts handed to Telegram's own queue go out on time.</p>
      <label class="ck"><input type="checkbox" checked={s.tg_silent === '1'} onchange={(e) => s.tg_silent = e.target.checked ? '1' : '0'} /> Send Telegram chat posts without sound</label>
      {#if s.tg_silent === '1'}<p class="muted">Notifications still appear. Posts already queued in Telegram keep their sound setting.</p>{/if}
      <div class="row"><button class="btn pri" disabled={!dirty} onclick={saveSettings}>Save settings</button></div>
    {:else if tab === 'groups'}
      <div class="row">
        <input class="inp" type="search" placeholder="Search {app.targets.length}…" bind:value={q} style="max-width:240px" />
        <select class="inp" bind:value={kind} style="max-width:150px"><option value="">All kinds</option>{#each Object.entries(KIND_LABEL) as [k, l]}<option value={k}>{l}</option>{/each}</select>
        <label class="ck"><input type="checkbox" bind:checked={onlyAllowed} /> Allowlisted only</label>
        <span style="flex:1"></span>
        <button class="btn" onclick={refreshTargets} disabled={refreshing || !app.connected}>{refreshing ? 'Loading…' : 'Refresh from WhatsApp'}</button>
      </div>
      <p class="muted">Allowlist = chats that may receive posts while safe mode is on. Assign a client to filter groups and posts by client.</p>
      <div class="tbl">
        <div class="tr th" role="row">
          <button class="sorth" onclick={() => sort('starred')} aria-label="Sort by starred" title="Sort by starred">★{arrow('starred')}</button>
          <span></span>
          <button class="sorth" onclick={() => sort('name')}>Name {arrow('name')}</button>
          <span class="sortpair"><button class="sorth" onclick={() => sort('kind')}>Kind {arrow('kind')}</button><button class="sorth" onclick={() => sort('members')}>Members {arrow('members')}</button></span>
          <button class="sorth" onclick={() => sort('client')}>Client {arrow('client')}</button>
          <button class="sorth" onclick={() => sort('allowed')}>Allowed {arrow('allowed')}</button>
        </div>
        {#each rows as t (t.jid)}
          {@const a = avatar(t.jid)}
          <div class="tr" class:off={!t.can_send}>
            <button class="star" class:on={t.starred} title="Star (shows first in pickers)" onclick={() => patchTarget(t, { starred: !t.starred })}>★</button>
            <span class="av" style="background:{a.bg}">{a.ini}</span>
            <span class="nm">{#if t.platform === 'telegram'}<Platform platform="telegram" /> {/if}{t.name}{#if t.parent && t.parent !== t.name}<i> · {t.parent}</i>{/if}{#if t.account}<b class="acc">{accountLabel(t.jid)}</b>{/if}</span>
            <span class="k">{KIND_LABEL[t.kind] || t.kind}{t.members ? ' · ' + t.members : ''}{t.can_send ? '' : ' · admins only'}</span>
            <select class="inp sm" value={t.client_id ?? ''} onchange={(e) => patchTarget(t, e.target.value ? { client_id: +e.target.value } : { no_client: true })} aria-label="Client">
              <option value="">No client</option>{#each app.clients as c}<option value={c.id}>{c.name}</option>{/each}
            </select>
            <label class="ck"><input type="checkbox" checked={t.allowed} onchange={() => patchTarget(t, { allowed: !t.allowed })} /> Allow</label>
          </div>
        {/each}
      </div>
    {:else if tab === 'clients' || tab === 'tags'}
      {@const list = tab === 'tags' ? app.tags : app.clients}
      {@const k = tab === 'tags' ? 'tag' : 'client'}
      <p class="muted">{tab === 'tags' ? 'Tags color posts on the calendar.' : 'Clients group posts and chats, so you can filter the calendar to one client.'} Edits save when you leave a field. Undo works here too.</p>
      {#each list as item (item.id)}
        <div class="nmd" class:client={k === 'client'}>
          <div class="nmr">
            <input type="color" value={item.color} onchange={(e) => saveNamed(k, { ...item, color: e.target.value })} aria-label="Color" />
            <input class="inp nmi" value={item.name} onchange={(e) => saveNamed(k, { ...item, name: e.target.value })} aria-label="Name" />
            {#if k === 'client'}<span class="muted cnt">{app.targets.filter((t) => t.client_id === item.id).length === 1 ? '1 chat' : `${app.targets.filter((t) => t.client_id === item.id).length} chats`}</span>{/if}
            <span class="sp"></span>
            <button class="btn danger sm" onclick={() => delNamed(k, item)}>Delete</button>
          </div>
          {#if k === 'client'}
            {@const mode = !item.quiet_start ? 'global' : item.quiet_start === item.quiet_end ? 'none' : 'custom'}
            <div class="qrow">
              <span class="qlbl">Quiet hours</span>
              <span class="qseg" role="radiogroup" aria-label="Quiet hours for {item.name}">
                <button class:on={mode === 'global'} onclick={() => saveNamed(k, { ...item, quiet_start: '', quiet_end: '', timezone: '' })}>Global</button>
                <button class:on={mode === 'custom'} onclick={() => mode !== 'custom' && saveNamed(k, { ...item, quiet_start: '22:00', quiet_end: '07:00', timezone: item.timezone || app.settings.timezone })}>Custom</button>
                <button class:on={mode === 'none'} onclick={() => saveNamed(k, { ...item, quiet_start: '00:00', quiet_end: '00:00', timezone: '' })}>None</button>
              </span>
              {#if mode === 'custom'}
                <span class="qtimes">
                  <input class="inp sm qt" type="time" value={item.quiet_start} onchange={(e) => saveNamed(k, { ...item, quiet_start: e.target.value })} aria-label="Quiet from" />
                  <span class="muted">to</span>
                  <input class="inp sm qt" type="time" value={item.quiet_end} onchange={(e) => saveNamed(k, { ...item, quiet_end: e.target.value })} aria-label="Quiet until" />
                  <select class="inp sm qz" value={item.timezone || app.settings.timezone} onchange={(e) => saveNamed(k, { ...item, timezone: e.target.value })} aria-label="Time zone">
                    {#each [...new Set([item.timezone || app.settings.timezone, ...ZONES])] as z}<option value={z}>{z.split('/').pop().replace('_', ' ')} ({tzShort(z)})</option>{/each}
                  </select>
                </span>
              {:else if mode === 'global'}
                <span class="muted qnote">Uses the global quiet hours, {app.settings.quiet_start} to {app.settings.quiet_end}.</span>
              {:else}
                <span class="muted qnote">Posts can go out at any hour.</span>
              {/if}
            </div>
          {/if}
        </div>
      {/each}
      {@const nw = tab === 'tags' ? newTag : newClient}
      <div class="row named">
        <input type="color" bind:value={nw.color} aria-label="Color" />
        <input class="inp" bind:value={nw.name} placeholder="New {k} name" onkeydown={(e) => e.key === 'Enter' && saveNamed(k, nw).then(() => (nw.name = ''))} />
        <button class="btn pri sm" disabled={!nw.name.trim()} onclick={() => saveNamed(k, nw).then(() => (nw.name = ''))}>Add {k}</button>
      </div>
    {:else if tab === 'accounts'}
      <h3>WhatsApp</h3>
      {#if wa?.linked && !app.demo}
        <p class="st"><span class="dot" class:on={app.connected}></span>{#if app.connected}Connected as <b>{wa.name || 'you'}</b> (+{wa.number}){:else}Linked as +{wa.number}, not connected right now{/if}</p>
        <p class="muted meta">
          {#if app.connected && wa.connected_since}Connected since {when(wa.connected_since)}.{:else if wa.last_disconnect}Last connected {when(wa.last_disconnect)}; Townsquare reconnects on its own.{/if}
          {#if wa.last_sync}Chats loaded {ago(wa.last_sync)}: {wa.chats} chats, {wa.allowlisted} allowlisted.{/if}
          Shows on your phone under Linked devices as “Townsquare” (or “Chrome (Mac OS)” if you linked with a typed code).
        </p>
        <div class="row">
          <button class="btn" onclick={refreshTargets} disabled={refreshing || !app.connected}>{refreshing ? 'Loading…' : 'Refresh chats'}</button>
          <button class="btn" onclick={waTest} disabled={!app.connected}>Send test to Message yourself</button>
        </div>
        <label class="ck"><input type="checkbox" checked={app.settings.alert_unlink === '1'} onchange={(e) => setAlert(e.target.checked)} /> Tell me on Telegram if WhatsApp unlinks <span class="muted">(test feature)</span></label>
        {#if app.settings.alert_unlink === '1' && app.telegram !== 'ready'}<p class="muted meta">Log in to Telegram below, or the alert has nowhere to go.</p>{/if}
      {/if}
      {#if wa && !wa.linked && !app.demo}
        {@const ls = wa.link?.state}
        {#if ls === 'code' || ls === 'waiting'}
          <p>On your phone, open <b>WhatsApp → Settings → Linked devices → Link a device</b> and scan this code. It refreshes on its own.</p>
          {#if ls === 'code'}<img class="tgqr" src="/api/whatsapp/qr.png?v={wa.link.version}" alt="WhatsApp link QR code" />{:else}<p class="muted">Getting a code…</p>{/if}
          {#if wa.link.ends}<p class="muted mono" aria-live="polite">{#if ls === 'code' && wa.link.expires}New QR code in {mmss(wa.link.expires - now)}{' · '}{/if}Linking closes in {mmss(wa.link.ends - now)}</p>{/if}
          {#if wa.link.pair_code}<p>Or choose <b>Link with phone number instead</b> and enter <b class="mono">{wa.link.pair_code}</b></p>
          {:else}
            <p>Using WhatsApp on this same phone? Get a code to type in instead.</p>
            <div class="row">
              <input class="inp" bind:value={waPhone} placeholder="Phone number with country code" style="max-width:220px" aria-label="Phone number with country code, for a code to type in" />
              <button class="btn sm" onclick={waLink} disabled={waBusy || !waPhone.trim()}>{waBusy ? 'Getting…' : 'Get a code'}</button>
            </div>
            {#if wa.link.message}<p class="err">{wa.link.message}</p>{/if}
          {/if}
        {:else if ls === 'linked'}
          <p class="st"><span class="dot on"></span>Linked. Connecting and loading your groups…</p>
        {:else}
          <p>Link your WhatsApp account, the same way you'd link WhatsApp Web. Townsquare then posts as you to the groups, channels and Status you choose.</p>
          <div class="row">
            <button class="btn pri" onclick={waLink} disabled={waBusy}>{waBusy ? 'Starting…' : 'Link WhatsApp'}</button>
            <input class="inp" bind:value={waPhone} placeholder="Phone number (optional)" style="max-width:220px" aria-label="Phone number with country code, for a code instead of a QR" />
            <span class="muted">Add your number with country code to also get a code you can type in.</span>
          </div>
          {#if wa.link?.state === 'error'}<p class="err">{wa.link.message}</p>{/if}
        {/if}
      {:else if app.demo}
        <p class="st"><span class="dot"></span>Demo mode: nothing connects or sends.</p>
      {/if}
      {#if wa?.linked && app.connected && !app.demo}
        <div class="row"><input class="inp" bind:value={chName} placeholder="New channel name" style="max-width:240px" aria-label="New WhatsApp channel name" onkeydown={(e) => e.key === 'Enter' && chName.trim() && createChannel()} /><button class="btn sm" onclick={createChannel} disabled={!chName.trim()}>Create WhatsApp channel</button></div>
      {/if}
      {#if wa?.linked && !app.demo}
        <div class="row">
          {#if waSure}<button class="btn danger sm" onclick={waLogout}>Unlink now</button><button class="btn sm" onclick={() => (waSure = false)}>Keep</button><span class="muted">Townsquare stops posting to WhatsApp until you link again.</span>
          {:else}<button class="btn danger sm" onclick={() => (waSure = true)}>Unlink WhatsApp</button>{/if}
        </div>
      {/if}

      <h3>Telegram</h3>
      {#if !tg}
        <p class="muted">Loading…</p>
      {:else if app.demo}
        <p class="st"><span class="dot"></span>Demo mode: nothing connects or sends.</p>
      {:else if !tg.configured}
        <p>Telegram needs a free app ID. Sign in at <a href="https://my.telegram.org" target="_blank" rel="noreferrer">my.telegram.org</a>, open <b>API development tools</b>, create an app (any name), and copy the two values here.</p>
        <div class="row">
          <input class="inp" bind:value={tgApp.api_id} placeholder="api_id (a number)" inputmode="numeric" style="max-width:180px" aria-label="api_id" />
          <input class="inp" bind:value={tgApp.api_hash} placeholder="api_hash" style="max-width:300px" aria-label="api_hash" />
          <button class="btn pri" onclick={tgSaveApp} disabled={tgBusy || !tgApp.api_id || !tgApp.api_hash}>Save</button>
        </div>
      {:else if tg.status === 'ready'}
        <p class="st"><span class="dot on"></span>Logged in as <b>{tg.user}</b>{tg.username ? ` (@${tg.username})` : ''} · {tg.chats} chats · {tg.allowlisted} allowlisted</p>
        <p class="muted">Posts go out as you in groups, and as the channel in channels. New Telegram chats start off the allowlist; allow them in Groups &amp; safety. Saved Messages is your own chat, safe for tests.</p>
        <div class="row"><button class="btn" onclick={tgRefresh} disabled={tgBusy}>Refresh chats</button><button class="btn" onclick={tgTest}>Send test to Saved Messages</button><span style="flex:1"></span><button class="btn danger" onclick={tgLogout}>Log out</button></div>
        <h3>Telegram's own queue</h3>
        <p class="muted">Hand Telegram posts to Telegram's servers ahead of time, so they go out even if this computer is off or asleep. Edits, moves, pauses and undo update what's queued. Stories always send live.</p>
        <div class="qseg">
          {#each [[0, 'Off'], [24, '24 hours ahead'], [48, '48 hours ahead'], [168, '7 days ahead']] as [h, l]}
            <button class:on={(tg.queue_hours || 0) === h} onclick={async () => { await act(api('PUT', '/api/settings', { tg_queue_hours: String(h) }), h ? `Telegram queue: ${l}` : 'Telegram queue off'); loadTG() }}>{l}</button>
          {/each}
        </div>
      {:else if tg.status === 'qr'}
        <p>On your phone, open <b>Telegram → Settings → Devices → Link Desktop Device</b> and scan this code. It refreshes on its own.</p>
        <img class="tgqr" src="/api/telegram/qr.png?v={tg.version}" alt="Telegram login QR code" />
      {:else if tg.status === 'password'}
        <p>Your account has two-step verification. Enter your Telegram password to finish.</p>
        <div class="row"><input class="inp" type="password" bind:value={tgPw} placeholder="Telegram password" style="max-width:260px" onkeydown={(e) => e.key === 'Enter' && tgPw && tgSendPw()} /><button class="btn pri" disabled={!tgPw || tgBusy} onclick={tgSendPw}>Log in</button></div>
        {#if tg.error}<p class="err">{tg.error}</p>{/if}
      {:else}
        <p>Log in with your own Telegram account, the same way you'd link Telegram Desktop. Townsquare can then post to the groups and channels you manage.</p>
        <div class="row"><button class="btn pri" onclick={tgLogin} disabled={tgBusy || tg.status === 'starting'}>{tg.status === 'starting' ? 'Connecting…' : 'Log in with QR code'}</button></div>
        {#if tg.error}<p class="err">{tg.error}</p>{/if}
      {/if}
      {#if tg?.configured && tg.status !== 'ready'}
        <p class="muted">Uses {tg.app_source === 'own' ? 'your own Telegram app ID' : 'Townsquare’s shared Telegram app ID'}.
          {#if tg.app_source === 'own'}<button class="lnk" onclick={tgResetApp} disabled={tgBusy}>Use the shared one</button>
          {:else}<button class="lnk" onclick={() => (tgOwn = !tgOwn)}>Use your own</button>{/if}</p>
        {#if tgOwn}
          <p class="muted">Get one at <a href="https://my.telegram.org" target="_blank" rel="noreferrer">my.telegram.org</a> → API development tools.</p>
          <div class="row">
            <input class="inp" bind:value={tgApp.api_id} placeholder="api_id (a number)" inputmode="numeric" style="max-width:180px" aria-label="api_id" />
            <input class="inp" bind:value={tgApp.api_hash} placeholder="api_hash" style="max-width:300px" aria-label="api_hash" />
            <button class="btn pri" onclick={tgSaveApp} disabled={tgBusy || !tgApp.api_id || !tgApp.api_hash}>Save</button>
          </div>
        {/if}
      {/if}
      {#if !app.demo}<h3>Telegram bot</h3>{/if}
      {#if tg?.bot}
        <p class="st"><span class="dot on"></span><b>{tg.bot.name}</b> (@{tg.bot.username}) · {tg.bot.chats} chats <span style="flex:1"></span><button class="btn sm" onclick={removeBot}>Remove</button></p>
        <p class="muted">Optional. Add @{tg.bot.username} as an admin to a group or channel and it shows up here with a “TG bot” badge. Send it /start to get a private test chat. Bot chats start off the allowlist.</p>
      {:else if !app.demo}
        <p class="muted">Optional: post as a bot instead of yourself. Create one with @BotFather in Telegram and paste its token.</p>
        <div class="row"><input class="inp mono" type="password" bind:value={botTok} placeholder="123456:ABC..." style="max-width:320px" aria-label="Bot token" /><button class="btn" onclick={saveBot} disabled={!botTok.trim()}>Save</button></div>
      {/if}
      {#if !app.demo && (extras.length || wa?.linked || tg?.status === 'ready')}
        <h3>{extras.length ? 'More accounts' : 'Another account?'}</h3>
        {#if !extras.length}<p class="muted">Most people use one WhatsApp and one Telegram account. Add another to post from a second number too, for example a client's own phone. Each chat then posts from the account it belongs to.</p>{/if}
        {#each extras as a (a.id)}
          <div class="acard">
            <div class="ahead">
              <span class="dot" class:on={a.connected}></span>
              {#if a.platform === 'telegram'}<Platform platform="telegram" />{:else}<span class="wa">WA</span>{/if}
              <input class="inp sm lbl" value={a.label} onchange={(e) => renameAcct(a, e.target.value)} aria-label="Account name" />
              <span class="muted">{a.who || (a.linked ? '' : 'not linked yet')}</span>
              <span class="sp"></span>
              {#if removing === a.id}<button class="btn danger sm" onclick={() => removeAcct(a)}>Remove now</button><button class="btn sm" onclick={() => (removing = 0)}>Keep</button>
              {:else}<button class="btn sm" onclick={() => (removing = a.id)}>Remove</button>{/if}
            </div>
            {#if a.linked}
              <p class="muted meta">{a.connected ? 'Connected' : 'Not connected right now'}{a.last_sync ? ` · chats loaded ${ago(a.last_sync)}: ${a.chats} chats, ${a.allowlisted} allowlisted` : ' · loading chats…'}. New chats start off the allowlist; allow them in Groups &amp; safety, where they show “{a.label}”.</p>
              <div class="row"><button class="btn sm" onclick={() => acctAction(a, 'refresh')} disabled={acctBusy || !a.connected}>Refresh chats</button></div>
            {:else if a.platform === 'whatsapp'}
              {#if a.link?.state === 'code'}
                <p>On the phone for <b>{a.label}</b>, open <b>WhatsApp → Settings → Linked devices → Link a device</b> and scan this code.</p>
                <img class="tgqr" src="/api/accounts/{a.id}/qr.png?v={a.link.version}" alt="QR code to link {a.label}" />
                {#if a.link.pair_code}<p>Or choose <b>Link with phone number instead</b> and enter <b class="mono">{a.link.pair_code}</b></p>{/if}
              {:else if a.link?.state === 'linked'}<p class="st"><span class="dot on"></span>Linked. Loading chats…</p>
              {:else if a.link?.state === 'waiting'}<p class="muted">Getting a code…</p>
              {:else}<div class="row"><button class="btn pri sm" onclick={() => acctAction(a, 'login')} disabled={acctBusy}>Show a new code</button>{#if a.link?.message}<span class="err">{a.link.message}</span>{/if}</div>{/if}
            {:else}
              {#if a.status === 'qr'}
                <p>In the Telegram account for <b>{a.label}</b>, open <b>Settings → Devices → Link Desktop Device</b> and scan this code.</p>
                <img class="tgqr" src="/api/accounts/{a.id}/qr.png?v={a.qr_version}" alt="QR code to log in {a.label}" />
              {:else if a.status === 'password'}
                <p>This account has two-step verification. Enter its Telegram password.</p>
                <div class="row"><input class="inp" type="password" bind:value={acctPw} style="max-width:240px" aria-label="Telegram password" /><button class="btn pri" disabled={!acctPw || acctBusy} onclick={() => acctAction(a, 'password', { password: acctPw }).then(() => (acctPw = ''))}>Log in</button></div>
              {:else}<div class="row"><button class="btn pri sm" onclick={() => acctAction(a, 'login')} disabled={acctBusy}>Log in with a QR code</button>{#if a.error}<span class="err">{a.error}</span>{/if}</div>{/if}
            {/if}
          </div>
        {/each}
        {#if adding}
          <div class="acard">
            <p><b>Add another {adding === 'telegram' ? 'Telegram account' : 'WhatsApp number'}</b></p>
            <div class="row">
              <input class="inp" bind:value={newLabel} placeholder="A short name, like “ISLA phone”" style="max-width:260px" aria-label="Account name" onkeydown={(e) => e.key === 'Enter' && newLabel.trim() && addAcct()} />
              {#if adding === 'whatsapp'}<input class="inp" bind:value={newPhone} placeholder="Its phone number (optional)" style="max-width:200px" aria-label="Phone number, for a typed code" />{/if}
              <button class="btn pri" onclick={addAcct} disabled={acctBusy || !newLabel.trim() || !!linking}>{acctBusy ? 'Starting…' : 'Continue'}</button>
              <button class="btn" onclick={() => (adding = '')}>Cancel</button>
            </div>
            {#if linking}<p class="muted">Finish linking {linking.label} first.</p>{/if}
          </div>
        {:else}
          <div class="row">
            {#if wa?.linked}<button class="lnk" onclick={() => (adding = 'whatsapp')}>+ Add another WhatsApp number</button>{/if}
            {#if tg?.status === 'ready'}<button class="lnk" onclick={() => (adding = 'telegram')}>+ Add another Telegram account</button>{/if}
          </div>
        {/if}
      {/if}
    {:else if tab === 'api'}
      <h3>Signed-in devices</h3>
      <p class="muted">Browsers that can use this web app. New devices sign in with a link sent to your WhatsApp, or one you make here.</p>
      <div class="row"><button class="btn" onclick={makeLink}>Make a sign-in link</button>{#if link}<input class="inp mono" readonly value={link} onfocus={(e) => e.target.select()} aria-label="Sign-in link" />{/if}</div>
      {#each sessions as d (d.id)}
        <div class="row named">
          <b style="min-width:160px">{deviceName(d.device)}{d.current ? ' (this device)' : ''}</b>
          <span class="muted" style="flex:1">last used {new Date(d.last_seen * 1000).toLocaleString()}</span>
          <button class="btn danger sm" onclick={() => signOut(d)}>{d.current ? 'Sign out' : 'Sign out device'}</button>
        </div>
      {:else}
        <p class="muted">No devices (demo mode doesn't need sign-in).</p>
      {/each}
      <h3>REST API</h3>
      <p class="muted">Everything in Townsquare is available to scripts and AI agents at <code>{base}</code>. Give the agent the guide first.</p>
      <div class="row links">
        <a class="btn sm" href="/api/v1/docs" target="_blank" rel="noreferrer">Interactive docs</a>
        <a class="btn sm" href="/api/v1/openapi.json" target="_blank" rel="noreferrer">OpenAPI 3.1 spec</a>
        <a class="btn sm" href="/api/v1/guide.md" target="_blank" rel="noreferrer">Agent guide (Markdown)</a>
      </div>
      <h3>Keys</h3>
      <p class="muted"><b>read</b>: look only. <b>write</b>: create, edit, schedule, undo. <b>admin</b>: also safe mode, allowlist and keys. Changes show in History as “API key name”.</p>
      {#if secret}
        <div class="secret">
          <b>Copy the key for “{secret.name}” now. It won't be shown again.</b>
          <div class="row"><code class="sv">{secret.value}</code><button class="btn sm pri" onclick={() => { navigator.clipboard?.writeText(secret.value); toast('Copied') }}>Copy</button><button class="btn sm" onclick={() => (secret = null)}>Done</button></div>
          <code class="sv small">curl -H "Authorization: Bearer {secret.value}" {base}/status</code>
        </div>
      {/if}
      <div class="row named">
        <input class="inp" bind:value={newKey.name} placeholder="Key name, e.g. claude or n8n" onkeydown={(e) => e.key === 'Enter' && newKey.name.trim() && createKey()} />
        <select class="inp" bind:value={newKey.scope} style="max-width:120px"><option value="read">read</option><option value="write">write</option><option value="admin">admin</option></select>
        <button class="btn pri sm" disabled={!newKey.name.trim()} onclick={createKey}>Create key</button>
      </div>
      {#each keys as k (k.id)}
        <div class="row named key" class:revoked={k.revoked_at}>
          <b style="min-width:140px">{k.name}</b><span class="scope">{k.scope}</span><code>{k.prefix}…</code>
          <span class="muted" style="flex:1">{k.revoked_at ? 'revoked' : k.last_used_at ? 'used ' + new Date(k.last_used_at * 1000).toLocaleString() : 'never used'}</span>
          {#if !k.revoked_at}<button class="btn danger sm" onclick={() => revokeKey(k)}>Revoke</button>{/if}
        </div>
      {/each}
      {#if cfg && !app.demo}
        <h3>Server</h3>
        <p class="muted">Where Townsquare listens. Use 0.0.0.0:8890 to reach it from other devices on your network, or a tailnet name for a private https address. Running now: {cfg.running.listen || 'not listening'}{cfg.running.tailscale ? ` and ${cfg.running.tailscale} on your tailnet` : ''}.</p>
        <div class="row">
          <input class="inp mono" bind:value={cfgEdit.listen} placeholder="127.0.0.1:8890" style="max-width:200px" aria-label="Listen address" />
          <input class="inp mono" bind:value={cfgEdit.tailscale} placeholder="tailnet name (optional)" style="max-width:200px" aria-label="Tailnet name" />
          <button class="btn" onclick={saveCfg} disabled={cfgEdit.listen === cfg.listen && cfgEdit.tailscale === cfg.tailscale}>Save</button>
          <button class="btn {cfg.restart_needed ? 'pri' : ''}" onclick={() => restartNow()}>Restart Townsquare</button>
        </div>
        <p class="muted">Restarts (and updates) wait until no post is due within 15 minutes.</p>
      {/if}
    {:else if tab === 'sets'}
      {#if editSet}
        <div class="row"><input class="inp" bind:value={editSet.name} placeholder="Set name, e.g. All chapter groups" />
          <select class="inp" bind:value={editSet.client_id} style="max-width:180px"><option value={null}>No client</option>{#each app.clients as c}<option value={c.id}>{c.name}</option>{/each}</select></div>
        <TargetPicker bind:selected={editSet.jids} />
        <div class="row"><button class="btn pri" disabled={!editSet.name.trim() || !editSet.jids.length} onclick={saveSet}>Save set ({editSet.jids.length})</button><button class="btn" onclick={() => (editSet = null)}>Cancel</button></div>
      {:else}
        <p class="muted">A group set adds many chats to a post in one click.</p>
        {#each app.sets as st (st.id)}
          <div class="row named">
            <b style="min-width:180px">{st.name}</b>
            <span class="muted" style="flex:1">{st.jids.slice(0, 4).map((j) => target(j).name).join(', ')}{st.jids.length > 4 ? ` +${st.jids.length - 4}` : ''}</span>
            <button class="btn sm" onclick={() => (editSet = JSON.parse(JSON.stringify(st)))}>Edit</button>
            <button class="btn danger sm" onclick={() => act(api('DELETE', `/api/sets/${st.id}`))}>Delete</button>
          </div>
        {/each}
        <button class="btn pri" onclick={() => (editSet = { name: '', client_id: null, jids: [] })}>New group set</button>
        {#if app.waLists.length}
          <h3 style="margin-top:18px">From WhatsApp</h3>
          <p class="muted">Your WhatsApp lists, Favorites and Business labels show up when you pick chats for a post. Change them in WhatsApp; they update here on their own (or with Refresh chats).</p>
          {#each app.waLists as l (l.account + ':' + l.id)}
            <div class="row named">
              <b style="min-width:180px">{l.kind === 'favorites' ? '♥ ' : ''}{l.name}</b>
              <span class="muted" style="flex:1">{#if l.jids.length}{l.jids.slice(0, 4).map((j) => target(j).name).join(', ')}{l.jids.length > 4 ? ` +${l.jids.length - 4}` : ''}{:else}No groups or channels in this list{/if}</span>
              <span class="muted">{l.kind === 'label' ? 'Business label' : l.kind === 'favorites' ? 'Favorites' : 'List'}</span>
            </div>
          {/each}
        {/if}
      {/if}
    {/if}
  </div>
</div>

<style>
  .scrim { position: fixed; inset: 0; background: rgba(17,27,33,.25); z-index: 470 }
  .modal { position: fixed; inset: 40px; max-width: 1000px; margin: 0 auto; background: var(--surface); border-radius: 14px; z-index: 480; display: grid; grid-template-columns: 190px 1fr; overflow: hidden; box-shadow: var(--shadow) }
  nav { background: #FBFAF8; border-right: 1px solid var(--line); padding: 14px 10px; display: flex; flex-direction: column; gap: 2px }
  nav b { font-size: 26px; margin: 0 8px 10px }
  nav button { border: 0; background: transparent; text-align: left; padding: 8px 10px; border-radius: 8px; color: var(--ink2) }
  nav button.on { background: var(--sunk); color: var(--ink); font-weight: 500 }
  .pane { overflow: auto; padding: 18px 22px; display: flex; flex-direction: column; gap: 8px }
  h3 { font: 600 20px/1 var(--display); text-transform: uppercase; color: var(--t800); margin: 10px 0 2px }
  .st { display: flex; align-items: center; gap: 8px; margin: 0 }
  .dot { width: 8px; height: 8px; border-radius: 50%; background: var(--rose) } .dot.on { background: var(--grass) }
  .safe { display: flex; gap: 12px; align-items: center; justify-content: space-between; padding: 10px 12px; border-radius: 10px; background: var(--sunk) }
  .safe.on { background: var(--amber-bg); border: 1px solid var(--amber-line); color: var(--amber-ink) }
  .row { display: flex; gap: 8px; align-items: center; flex-wrap: wrap }
  .grid { display: grid; grid-template-columns: 1fr 1fr; gap: 10px 20px }
  .grid label { display: flex; flex-direction: column; gap: 4px; font-size: 12px; color: var(--muted) }
  .grid span { display: flex; gap: 6px; align-items: center; color: var(--ink2) }
  .grid .inp { width: 90px }
  .ck { display: inline-flex; gap: 5px; align-items: center; font-size: 12.5px; white-space: nowrap }
  .ck input { accent-color: var(--t800) }
  .tbl { border: 1px solid var(--line2); border-radius: 10px; overflow: auto; flex: 1; min-height: 200px }
  .tr { display: grid; grid-template-columns: 22px 20px minmax(160px, 1fr) 150px 140px 76px; gap: 8px; align-items: center; padding: 5px 10px; border-bottom: 1px solid var(--line2) }
  .tr.off { opacity: .55 }
  .tr.th { position: sticky; top: 0; background: #FBFAF8; z-index: 1; padding-top: 4px; padding-bottom: 4px }
  .sorth { border: 0; background: transparent; padding: 3px 4px; border-radius: 5px; text-align: left; font: 500 10.5px var(--mono); letter-spacing: .08em; text-transform: uppercase; color: var(--muted); white-space: nowrap }
  .sorth:hover { background: var(--sunk); color: var(--ink) }
  .sortpair { display: flex; gap: 2px }
  .tr .av { border: 0; width: 20px; height: 20px }
  .nm { white-space: nowrap; overflow: hidden; text-overflow: ellipsis } .nm i { color: var(--muted); font-style: normal }
  .k { font-size: 11px; color: var(--muted); white-space: nowrap; overflow: hidden; text-overflow: ellipsis }
  .inp.sm { padding: 3px 6px; font-size: 12px }
  .star { border: 0; background: transparent; color: #D5D9D7; font-size: 14px; padding: 0 }
  .star.on { color: #D9962B }
  .named input[type=color] { width: 32px; height: 30px; border: 1px solid var(--line); border-radius: 6px; padding: 2px; background: #fff }
  .named .inp { max-width: 280px }
  code { font: 12px var(--mono); background: var(--sunk); padding: 2px 6px; border-radius: 5px }
  .links { margin: 4px 0 6px }
  .links a { text-decoration: none; color: var(--ink) }
  .secret { background: var(--amber-bg); border: 1px solid var(--amber-line); color: var(--amber-ink); border-radius: 10px; padding: 10px 12px; display: flex; flex-direction: column; gap: 8px }
  .sv { background: #fff; word-break: break-all; padding: 6px 8px } .sv.small { font-size: 11px; color: var(--ink2) }
  .scope { font: 500 11px var(--mono); background: #E3F2EE; color: var(--t800); border-radius: 4px; padding: 1px 6px }
  .key.revoked { opacity: .5 }
  .tgqr { width: 240px; height: 240px; image-rendering: pixelated; border-radius: 10px; border: 1px solid var(--line); background: #fff; padding: 8px }
  .lnk { border: 0; background: none; padding: 0; color: var(--sky); font-weight: 500; text-decoration: underline; text-underline-offset: 2px }
  .nmd { border: 1px solid var(--line2); border-radius: 10px; padding: 8px 10px; margin-bottom: 8px; display: flex; flex-direction: column; gap: 8px }
  .nmd:not(.client) { border: 0; padding: 0 0 2px; margin-bottom: 4px }
  .nmr { display: flex; align-items: center; gap: 8px }
  .nmr input[type='color'] { width: 34px; height: 30px; padding: 2px; border: 1px solid var(--line); border-radius: 7px; background: #fff; flex: none }
  .nmi { max-width: 280px }
  .nmr .sp { flex: 1 }
  .cnt { font-size: 12px; white-space: nowrap }
  .qrow { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; padding-left: 42px }
  .qlbl { font: 500 10.5px/1 var(--mono); letter-spacing: .08em; text-transform: uppercase; color: var(--muted) }
  .qtimes { display: inline-flex; align-items: center; gap: 6px; flex-wrap: wrap }
  .qtimes .qt { width: 112px }
  .qtimes .qz { width: auto; max-width: 190px }
  .qnote { font-size: 12px }
  @media (max-width: 700px) { .qrow { padding-left: 0 } .nmi { max-width: none } }
  .accts { display: flex; flex-direction: column; gap: 6px }
  .accts .st { display: flex; gap: 8px; align-items: center; margin: 0; font-size: 13px }
  .accts .st b { min-width: 100px }
  .accts .lnk { align-self: flex-start; margin-top: 2px }
  .meta { font-size: 12.5px; margin: 2px 0 8px }
  .acard { border: 1px solid var(--line2); border-radius: 10px; padding: 10px 12px; margin-bottom: 8px; display: flex; flex-direction: column; gap: 6px }
  .acard p { margin: 0 }
  .ahead { display: flex; align-items: center; gap: 8px }
  .ahead .lbl { max-width: 220px; font-weight: 600 }
  .ahead .sp { flex: 1 }
  .wa { font: 600 9.5px var(--mono); background: #E2F6E9; color: #1E7A3A; border-radius: 4px; padding: 1px 4px }
  .acc { margin-left: 6px; font: 600 10.5px var(--sans); color: var(--t800); background: var(--sky-soft); border-radius: 5px; padding: 1px 6px }
  .err { color: #9B1C2C; background: #FDE4E7; padding: 6px 10px; border-radius: 8px; margin: 0 }
  .qseg { display: inline-flex; align-items: center; gap: 2px } .qseg .muted { margin-right: 4px; font-size: 12px }
  .qseg button { border: 1px solid var(--line); background: #fff; font-size: 12px; padding: 3px 8px; border-radius: 6px } .qseg button.on { background: var(--t800); border-color: var(--t800); color: #fff } .qt { width: 110px !important } .qz { max-width: 170px }
  @media (max-width: 920px) {
    .modal { inset: 0; border-radius: 0; grid-template-columns: 1fr; grid-template-rows: auto 1fr }
    nav { flex-direction: row; overflow-x: auto; border-right: 0; border-bottom: 1px solid var(--line); padding: 8px; align-items: center; gap: 4px }
    nav b { font-size: 22px; margin: 0 6px 0 4px }
    nav button { white-space: nowrap; padding: 8px 10px }
    .pane { padding: 14px }
    .grid { grid-template-columns: 1fr }
    .tr { grid-template-columns: 22px 20px minmax(0, 1fr) 70px; row-gap: 4px }
    .tr .k { grid-column: 3 / 5; grid-row: 2 }
    .tr select { grid-column: 3; grid-row: 3 }
    .tr .ck { grid-column: 4; grid-row: 3 }
    .tr.th .sortpair, .tr.th > :nth-child(5) { display: none }
    .tr.th > :nth-child(6) { grid-column: 4; grid-row: 1 }
    .safe { flex-direction: column; align-items: flex-start }
  }
</style>
