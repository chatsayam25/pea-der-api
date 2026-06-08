package webui

const dashboardHTML = `<!DOCTYPE html>
<html lang="th">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>SCADA-SIM — IEC 61850 PQM Test System</title>
<style>
  @import url('https://fonts.googleapis.com/css2?family=Share+Tech+Mono&family=Barlow:wght@300;400;600;700&display=swap');

  :root {
    --bg:       #0a0e14;
    --panel:    #0f1520;
    --border:   #1e2d42;
    --accent:   #00d4ff;
    --accent2:  #00ff9d;
    --warn:     #ffa500;
    --danger:   #ff3d5a;
    --text:     #c8d8e8;
    --muted:    #4a6080;
    --mono:     'Share Tech Mono', monospace;
    --sans:     'Barlow', sans-serif;
  }

  * { box-sizing: border-box; margin: 0; padding: 0; }
  body { background: var(--bg); color: var(--text); font-family: var(--sans); font-size: 13px; overflow-x: hidden; }

  /* ── Header ── */
  header {
    display: flex; align-items: center; justify-content: space-between;
    padding: 10px 20px;
    background: var(--panel);
    border-bottom: 1px solid var(--border);
  }
  .logo { font-family: var(--mono); font-size: 16px; color: var(--accent); letter-spacing: 2px; }
  .logo span { color: var(--accent2); }
  .status-bar { display: flex; gap: 20px; align-items: center; font-family: var(--mono); font-size: 11px; }
  .status-dot { width: 8px; height: 8px; border-radius: 50%; display: inline-block; margin-right: 5px; animation: pulse 2s infinite; }
  .dot-ok  { background: var(--accent2); box-shadow: 0 0 8px var(--accent2); }
  .dot-err { background: var(--danger);  box-shadow: 0 0 8px var(--danger); animation: none; }
  @keyframes pulse { 0%,100%{opacity:1} 50%{opacity:.4} }

  .clock { font-family: var(--mono); color: var(--accent); font-size: 14px; }

  /* ── Layout ── */
  .main { display: grid; grid-template-columns: 260px 1fr; gap: 0; height: calc(100vh - 48px); }

  /* ── Sidebar ── */
  .sidebar {
    background: var(--panel); border-right: 1px solid var(--border);
    overflow-y: auto; padding: 12px;
    display: flex; flex-direction: column; gap: 8px;
  }
  .sidebar-title { font-family: var(--mono); font-size: 10px; color: var(--muted); letter-spacing: 2px; padding: 4px 0; }

  .device-card {
    border: 1px solid var(--border); border-radius: 4px; padding: 10px 12px;
    cursor: pointer; transition: all .15s;
    position: relative; overflow: hidden;
  }
  .device-card:hover { border-color: var(--accent); background: #111d2e; }
  .device-card.active { border-color: var(--accent); background: #0d1e30; }
  .device-card::before {
    content: ''; position: absolute; left: 0; top: 0; bottom: 0; width: 3px;
    background: var(--muted);
  }
  .device-card.active::before, .device-card:hover::before { background: var(--accent); }
  .device-card.fault::before { background: var(--danger) !important; }

  .dev-ied { font-family: var(--mono); font-size: 12px; color: var(--accent); }
  .dev-desc { font-size: 11px; color: var(--text); margin: 2px 0; }
  .dev-loc { font-size: 10px; color: var(--muted); }
  .dev-type { display: inline-block; font-size: 9px; padding: 1px 6px; border-radius: 10px; margin-top: 4px; font-family: var(--mono); }
  .type-substation { background: #0d2040; color: var(--accent); }
  .type-factory     { background: #201000; color: var(--warn); }
  .type-solar_pv    { background: #0a2010; color: var(--accent2); }
  .type-feeder      { background: #1a1a2e; color: #a070ff; }

  /* ── Main content ── */
  .content { overflow-y: auto; padding: 14px; display: flex; flex-direction: column; gap: 12px; }

  /* ── Stats bar ── */
  .stats-row { display: grid; grid-template-columns: repeat(4, 1fr); gap: 10px; }
  .stat-card {
    background: var(--panel); border: 1px solid var(--border); border-radius: 4px;
    padding: 12px 16px;
  }
  .stat-label { font-size: 10px; color: var(--muted); letter-spacing: 1px; font-family: var(--mono); }
  .stat-value { font-family: var(--mono); font-size: 22px; color: var(--accent); margin-top: 4px; }
  .stat-value.ok { color: var(--accent2); }
  .stat-value.warn { color: var(--warn); }
  .stat-value.err { color: var(--danger); }

  /* ── Measurement Grid ── */
  .meas-section { background: var(--panel); border: 1px solid var(--border); border-radius: 4px; padding: 14px; }
  .section-header {
    display: flex; align-items: center; justify-content: space-between;
    margin-bottom: 12px; padding-bottom: 8px; border-bottom: 1px solid var(--border);
  }
  .section-title { font-family: var(--mono); font-size: 11px; color: var(--accent); letter-spacing: 2px; }
  .section-ts { font-family: var(--mono); font-size: 10px; color: var(--muted); }

  .meas-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(140px, 1fr)); gap: 8px; }
  .meas-item { background: #090d14; border: 1px solid var(--border); border-radius: 3px; padding: 8px 10px; }
  .meas-name { font-size: 9px; color: var(--muted); font-family: var(--mono); letter-spacing: 1px; }
  .meas-val  { font-family: var(--mono); font-size: 16px; color: var(--text); margin: 3px 0 0; }
  .meas-unit { font-size: 9px; color: var(--muted); }
  .meas-val.highlight { color: var(--accent); }
  .meas-val.warn { color: var(--warn); }
  .meas-val.danger { color: var(--danger); }

  /* ── Fault injection ── */
  .fault-bar {
    display: flex; align-items: center; gap: 10px;
    background: var(--panel); border: 1px solid var(--border); border-radius: 4px;
    padding: 10px 14px;
  }
  .fault-label { font-family: var(--mono); font-size: 10px; color: var(--muted); flex-shrink: 0; }
  .fault-btn {
    font-family: var(--mono); font-size: 11px; padding: 4px 14px;
    border-radius: 2px; border: 1px solid; cursor: pointer; background: transparent;
    transition: all .15s;
  }
  .fault-btn.danger { border-color: var(--danger); color: var(--danger); }
  .fault-btn.danger:hover { background: var(--danger); color: #000; }
  .fault-btn.warn { border-color: var(--warn); color: var(--warn); }
  .fault-btn.warn:hover { background: var(--warn); color: #000; }
  .fault-btn.ok { border-color: var(--accent2); color: var(--accent2); }
  .fault-btn.ok:hover { background: var(--accent2); color: #000; }

  /* ── Event log ── */
  .event-log {
    background: var(--panel); border: 1px solid var(--border); border-radius: 4px;
    padding: 12px; flex: 1; min-height: 200px;
  }
  .log-body { height: 180px; overflow-y: auto; font-family: var(--mono); font-size: 11px; }
  .log-row { display: grid; grid-template-columns: 90px 150px 60px 50px 70px; gap: 8px; padding: 3px 0; border-bottom: 1px solid #111; }
  .log-row:hover { background: #0d1520; }
  .log-time { color: var(--muted); }
  .log-dev  { color: var(--accent); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .log-cls  { color: #8080ff; }
  .log-ok   { color: var(--accent2); }
  .log-err  { color: var(--danger); }
  .log-lat  { color: var(--muted); text-align: right; }

  /* ── Scrollbar ── */
  ::-webkit-scrollbar { width: 4px; }
  ::-webkit-scrollbar-track { background: var(--bg); }
  ::-webkit-scrollbar-thumb { background: var(--border); border-radius: 2px; }
  ::-webkit-scrollbar-thumb:hover { background: var(--muted); }

  .badge { display: inline-block; padding: 1px 6px; border-radius: 2px; font-size: 9px; font-family: var(--mono); }
  .badge-api-ok  { background: #0a2010; color: var(--accent2); border: 1px solid var(--accent2); }
  .badge-api-err { background: #200a0a; color: var(--danger); border: 1px solid var(--danger); }

  .phase-row { display: flex; gap: 6px; }
  .phase-box { flex: 1; background: #090d14; border: 1px solid var(--border); border-radius: 3px; padding: 6px 8px; }
  .phase-label { font-size: 9px; font-family: var(--mono); color: var(--muted); }
  .phase-val { font-family: var(--mono); font-size: 13px; }

  .two-col { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
</style>
</head>
<body>

<header>
  <div class="logo">SCADA<span>-SIM</span> &nbsp;|&nbsp; IEC 61850 PQM Gateway Tester</div>
  <div class="status-bar">
    <a href="/manage" style="font-family:var(--mono);font-size:10px;color:var(--muted);text-decoration:none;padding:3px 10px;border:1px solid var(--border);border-radius:2px;transition:all .15s" onmouseover="this.style.color='var(--accent2)';this.style.borderColor='var(--accent2)'" onmouseout="this.style.color='var(--muted)';this.style.borderColor='var(--border)'">⚙ จัดการโรงไฟฟ้า</a>
    <span id="api-badge" class="badge badge-api-err">DER API: —</span>
    <span><span class="status-dot dot-ok" id="sim-dot"></span>SIM RUNNING</span>
    <span class="clock" id="clock">--:--:--</span>
  </div>
</header>

<div class="main">
  <!-- Sidebar: device list -->
  <aside class="sidebar">
    <div class="sidebar-title">● PQM DEVICES</div>
    <div id="device-list"></div>
  </aside>

  <!-- Main content -->
  <div class="content">

    <!-- Stats -->
    <div class="stats-row">
      <div class="stat-card">
        <div class="stat-label">TOTAL SENT</div>
        <div class="stat-value ok" id="stat-sent">0</div>
      </div>
      <div class="stat-card">
        <div class="stat-label">FAILED</div>
        <div class="stat-value err" id="stat-fail">0</div>
      </div>
      <div class="stat-card">
        <div class="stat-label">SUCCESS RATE</div>
        <div class="stat-value" id="stat-rate">—</div>
      </div>
      <div class="stat-card">
        <div class="stat-label">AVG LATENCY</div>
        <div class="stat-value" id="stat-lat">—</div>
      </div>
    </div>

    <!-- Fault injection -->
    <div class="fault-bar">
      <span class="fault-label">FAULT INJECT &gt;</span>
      <span id="fault-device-label" style="font-family:var(--mono);font-size:11px;color:var(--accent)">เลือก device ก่อน</span>
      <button class="fault-btn danger" onclick="injectFault('sag')">⚡ Voltage Sag</button>
      <button class="fault-btn warn"   onclick="injectFault('pf_drop')">⚠ PF Drop</button>
      <button class="fault-btn ok"     onclick="injectFault('none')">✓ Clear Fault</button>
    </div>

    <!-- Measurement panels -->
    <div class="two-col">
      <!-- MMXU -->
      <div class="meas-section">
        <div class="section-header">
          <span class="section-title">▸ MMXU — MEASUREMENT</span>
          <span class="section-ts" id="mmxu-ts">—</span>
        </div>
        <div class="meas-grid" id="mmxu-grid"></div>
      </div>

      <!-- MSQI -->
      <div class="meas-section">
        <div class="section-header">
          <span class="section-title">▸ MSQI — SEQUENCE & IMBALANCE</span>
          <span class="section-ts" id="msqi-ts">—</span>
        </div>
        <div class="meas-grid" id="msqi-grid"></div>
      </div>
    </div>

    <!-- MHAN Harmonics -->
    <div class="meas-section">
      <div class="section-header">
        <span class="section-title">▸ MHAN — HARMONICS / THD</span>
        <span class="section-ts" id="mhan-ts">—</span>
      </div>
      <div id="mhan-phases" class="phase-row"></div>
    </div>

    <!-- Event log -->
    <div class="event-log">
      <div class="section-header" style="margin-bottom:8px;padding-bottom:6px;border-bottom:1px solid var(--border)">
        <span class="section-title">▸ PUBLISH EVENT LOG</span>
        <span style="font-family:var(--mono);font-size:10px;color:var(--muted)">→ DER API</span>
      </div>
      <div class="log-body" id="log-body"></div>
    </div>

  </div>
</div>

<script>
// ─── State ───────────────────────────────────────────────────────────────────
let devices = [];
let selectedDevice = null;
let ws = null;

// ─── Clock ───────────────────────────────────────────────────────────────────
setInterval(() => {
  document.getElementById('clock').textContent = new Date().toLocaleTimeString('th-TH');
}, 500);

// ─── WebSocket ───────────────────────────────────────────────────────────────
function connectWS() {
  ws = new WebSocket('ws://' + location.host + '/ws');
  ws.onmessage = e => {
    const msg = JSON.parse(e.data);
    if (msg.type === 'tick') {
      updateStats(msg.stats);
      updateDevices(msg.devices);
      if (msg.event) appendLog(msg.event);
      if (selectedDevice) renderSelected();
    }
  };
  ws.onclose = () => setTimeout(connectWS, 2000);
}
connectWS();

// ─── Polling fallback ─────────────────────────────────────────────────────────
setInterval(fetchAll, 2000);
function fetchAll() {
  fetch('/api/devices').then(r=>r.json()).then(d => { devices = d; renderDeviceList(); if(selectedDevice) renderSelected(); });
  fetch('/api/stats').then(r=>r.json()).then(d => updateStats(d));
  fetch('/api/events').then(r=>r.json()).then(renderLog);
}
fetchAll();

// ─── Stats ────────────────────────────────────────────────────────────────────
function updateStats(s) {
  if (!s) return;
  const st = s.stats || s;
  document.getElementById('stat-sent').textContent = (st.total_sent||0).toLocaleString();
  document.getElementById('stat-fail').textContent = (st.total_failed||0).toLocaleString();
  const rate = st.success_rate;
  const rEl = document.getElementById('stat-rate');
  rEl.textContent = rate != null ? rate.toFixed(1)+'%' : '—';
  rEl.className = 'stat-value ' + (rate >= 95 ? 'ok' : rate >= 80 ? 'warn' : 'err');
  const lat = st.avg_latency_ms;
  document.getElementById('stat-lat').textContent = lat ? lat.toFixed(0)+'ms' : '—';

  const badge = document.getElementById('api-badge');
  if (s.api_online) {
    badge.textContent = 'DER API: ONLINE'; badge.className = 'badge badge-api-ok';
  } else {
    badge.textContent = 'DER API: OFFLINE'; badge.className = 'badge badge-api-err';
  }
}

// ─── Device list ──────────────────────────────────────────────────────────────
function updateDevices(devs) { if(devs) { devices = devs; renderDeviceList(); } }

function renderDeviceList() {
  const el = document.getElementById('device-list');
  el.innerHTML = '';
  devices.forEach(d => {
    const card = document.createElement('div');
    const isActive = selectedDevice && selectedDevice.ied_name === d.ied_name;
    card.className = 'device-card' + (isActive ? ' active' : '');
    const snap = d.snapshot;
    const power = snap ? (snap.PowerTotal/1000).toFixed(1) + ' kW' : '—';
    const pf = snap ? snap.PowerFactorTotal.toFixed(3) : '—';
    card.innerHTML = ` + "`" + `
      <div class="dev-ied">${d.ied_name}</div>
      <div class="dev-desc">${d.description}</div>
      <div class="dev-loc">${d.location}</div>
      <div style="display:flex;justify-content:space-between;margin-top:6px;align-items:center">
        <span class="dev-type type-${d.type}">${d.type}</span>
        <span style="font-family:var(--mono);font-size:11px;color:var(--accent2)">${power}</span>
      </div>` + "`" + `;
    card.onclick = () => { selectedDevice = d; renderSelected(); renderDeviceList(); };
    el.appendChild(card);
  });
}

function renderSelected() {
  const d = devices.find(x => selectedDevice && x.ied_name === selectedDevice.ied_name);
  if (!d) return;
  selectedDevice = d;
  document.getElementById('fault-device-label').textContent = d.ied_name;

  const snap = d.snapshot;
  if (!snap) return;
  const ts = snap.Timestamp ? new Date(snap.Timestamp).toLocaleTimeString('th-TH') : '—';

  // MMXU
  document.getElementById('mmxu-ts').textContent = ts;
  renderMMXU(snap);

  // MSQI
  document.getElementById('msqi-ts').textContent = ts;
  renderMSQI(snap);

  // MHAN
  document.getElementById('mhan-ts').textContent = ts;
  renderMHAN(snap);
}

// ─── MMXU render ─────────────────────────────────────────────────────────────
function renderMMXU(snap) {
  const g = document.getElementById('mmxu-grid');
  const pf = snap.PowerFactorTotal;
  const pfClass = pf < 0.85 ? 'danger' : pf < 0.90 ? 'warn' : 'highlight';
  const fHz = snap.Frequency;
  const fClass = Math.abs(fHz - 50) > 0.1 ? 'warn' : 'highlight';
  g.innerHTML = mItem('Va', snap.VoltageA, 'V') + mItem('Vb', snap.VoltageB, 'V') + mItem('Vc', snap.VoltageC, 'V') +
    mItem('Ia', snap.CurrentA, 'A') + mItem('Ib', snap.CurrentB, 'A') + mItem('Ic', snap.CurrentC, 'A') +
    mItem('P total', (snap.PowerTotal/1000).toFixed(2), 'kW', 'highlight') +
    mItem('Q total', (snap.ReactivePowerTotal/1000).toFixed(2), 'kVAR') +
    mItem('S total', (snap.ApparentPowerTotal/1000).toFixed(2), 'kVA') +
    mItem('PF', snap.PowerFactorTotal.toFixed(4), '', pfClass) +
    mItem('Freq', fHz.toFixed(4), 'Hz', fClass) +
    mItem('Quality', snap.Quality, '', snap.Quality === 'good' ? 'highlight' : 'danger');
}

// ─── MSQI render ─────────────────────────────────────────────────────────────
function renderMSQI(snap) {
  const g = document.getElementById('msqi-grid');
  const vuClass = snap.VoltageUnbalance > 2 ? 'danger' : snap.VoltageUnbalance > 1 ? 'warn' : '';
  const iuClass = snap.CurrentUnbalance > 5 ? 'danger' : snap.CurrentUnbalance > 3 ? 'warn' : '';
  g.innerHTML =
    mItem('V+ seq', snap.VoltagePosSeq.toFixed(2), 'V') +
    mItem('V− seq', snap.VoltageNegSeq.toFixed(4), 'V') +
    mItem('V0 seq', snap.VoltageZeroSeq.toFixed(4), 'V') +
    mItem('I+ seq', snap.CurrentPosSeq.toFixed(2), 'A') +
    mItem('I− seq', snap.CurrentNegSeq.toFixed(4), 'A') +
    mItem('I0 seq', snap.CurrentZeroSeq.toFixed(4), 'A') +
    mItem('V Unbal', snap.VoltageUnbalance.toFixed(3), '%', vuClass) +
    mItem('I Unbal', snap.CurrentUnbalance.toFixed(3), '%', iuClass);
}

// ─── MHAN render ─────────────────────────────────────────────────────────────
function renderMHAN(snap) {
  const el = document.getElementById('mhan-phases');
  const phases = [
    { label: 'Phase A', h: snap.HarmonicsA },
    { label: 'Phase B', h: snap.HarmonicsB },
    { label: 'Phase C', h: snap.HarmonicsC },
  ];
  el.innerHTML = phases.map(p => {
    const h = p.h || {};
    const vthd = (h.VoltageTHD||0).toFixed(2);
    const ithd = (h.CurrentTHD||0).toFixed(2);
    const vthdClass = h.VoltageTHD > 5 ? 'color:var(--danger)' : h.VoltageTHD > 3 ? 'color:var(--warn)' : 'color:var(--accent2)';
    const ithdClass = h.CurrentTHD > 5 ? 'color:var(--danger)' : h.CurrentTHD > 3 ? 'color:var(--warn)' : 'color:var(--text)';
    return ` + "`" + `
      <div class="phase-box">
        <div class="phase-label">${p.label}</div>
        <div style="display:grid;grid-template-columns:1fr 1fr;gap:6px;margin-top:6px">
          <div><div class="meas-name">V-THD</div><div class="phase-val" style="${vthdClass}">${vthd}%</div></div>
          <div><div class="meas-name">I-THD</div><div class="phase-val" style="${ithdClass}">${ithd}%</div></div>
          <div><div class="meas-name">H3 V/I</div><div class="phase-val" style="font-size:11px">${(h.VH3||0).toFixed(2)}/${(h.IH3||0).toFixed(2)}%</div></div>
          <div><div class="meas-name">H5 V/I</div><div class="phase-val" style="font-size:11px">${(h.VH5||0).toFixed(2)}/${(h.IH5||0).toFixed(2)}%</div></div>
          <div><div class="meas-name">H7 V/I</div><div class="phase-val" style="font-size:11px">${(h.VH7||0).toFixed(2)}/${(h.IH7||0).toFixed(2)}%</div></div>
          <div><div class="meas-name">H11 V/I</div><div class="phase-val" style="font-size:11px">${(h.VH11||0).toFixed(2)}/${(h.IH11||0).toFixed(2)}%</div></div>
        </div>
      </div>` + "`" + `;
  }).join('');
}

// ─── Log ─────────────────────────────────────────────────────────────────────
function renderLog(events) {
  const el = document.getElementById('log-body');
  const reversed = [...events].reverse();
  el.innerHTML = reversed.map(e => ` + "`" + `
    <div class="log-row">
      <span class="log-time">${e.time}</span>
      <span class="log-dev">${e.device}</span>
      <span class="log-cls">${e.data_class}</span>
      <span class="${e.status === 'ok' ? 'log-ok' : 'log-err'}">${e.status.toUpperCase()}</span>
      <span class="log-lat">${e.latency}</span>
    </div>` + "`" + `).join('');
}

function appendLog(e) {
  const el = document.getElementById('log-body');
  const row = document.createElement('div');
  row.className = 'log-row';
  row.innerHTML = ` + "`" + `
    <span class="log-time">${e.time}</span>
    <span class="log-dev">${e.device}</span>
    <span class="log-cls">${e.data_class}</span>
    <span class="${e.status==='ok'?'log-ok':'log-err'}">${e.status.toUpperCase()}</span>
    <span class="log-lat">${e.latency}</span>` + "`" + `;
  el.insertBefore(row, el.firstChild);
  if (el.children.length > 80) el.removeChild(el.lastChild);
}

// ─── Fault injection ──────────────────────────────────────────────────────────
function injectFault(faultType) {
  if (!selectedDevice) { alert('เลือก device ก่อน'); return; }
  fetch('/api/fault', {
    method: 'POST',
    headers: {'Content-Type':'application/json'},
    body: JSON.stringify({ ied_name: selectedDevice.ied_name, fault_type: faultType })
  }).then(r => r.json()).then(d => console.log('fault:', d));
}

// ─── Helpers ─────────────────────────────────────────────────────────────────
function mItem(name, val, unit, cls='') {
  return ` + "`" + `<div class="meas-item">
    <div class="meas-name">${name}</div>
    <div class="meas-val ${cls}">${val}<span class="meas-unit"> ${unit}</span></div>
  </div>` + "`" + `;
}
</script>
</body>
</html>`
