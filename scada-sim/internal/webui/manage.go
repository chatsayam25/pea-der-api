package webui

const manageHTML = `<!DOCTYPE html>
<html lang="th">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>SCADA-SIM — จัดการโรงไฟฟ้า</title>
<style>
  @import url('https://fonts.googleapis.com/css2?family=Share+Tech+Mono&family=Barlow:wght@300;400;600;700&display=swap');

  :root {
    --bg:      #0a0e14;
    --panel:   #0f1520;
    --border:  #1e2d42;
    --accent:  #00d4ff;
    --accent2: #00ff9d;
    --warn:    #ffa500;
    --danger:  #ff3d5a;
    --text:    #c8d8e8;
    --muted:   #4a6080;
    --mono:    'Share Tech Mono', monospace;
    --sans:    'Barlow', sans-serif;
  }

  * { box-sizing: border-box; margin: 0; padding: 0; }
  body { background: var(--bg); color: var(--text); font-family: var(--sans); font-size: 13px; }

  /* ── Header ── */
  header {
    display: flex; align-items: center; justify-content: space-between;
    padding: 10px 24px;
    background: var(--panel);
    border-bottom: 1px solid var(--border);
  }
  .logo { font-family: var(--mono); font-size: 16px; color: var(--accent); letter-spacing: 2px; }
  .logo span { color: var(--accent2); }
  .nav { display: flex; gap: 12px; }
  .nav a {
    font-family: var(--mono); font-size: 11px; color: var(--muted);
    text-decoration: none; padding: 4px 12px;
    border: 1px solid transparent; border-radius: 2px;
    transition: all .15s;
  }
  .nav a:hover { color: var(--accent); border-color: var(--border); }
  .nav a.active { color: var(--accent2); border-color: var(--accent2); }

  /* ── Page ── */
  .page { max-width: 1100px; margin: 0 auto; padding: 24px; display: flex; flex-direction: column; gap: 20px; }

  /* ── Section ── */
  .section { background: var(--panel); border: 1px solid var(--border); border-radius: 4px; }
  .section-header {
    display: flex; align-items: center; justify-content: space-between;
    padding: 12px 16px; border-bottom: 1px solid var(--border);
  }
  .section-title { font-family: var(--mono); font-size: 11px; color: var(--accent); letter-spacing: 2px; }
  .section-body { padding: 16px; }

  /* ── Device Table ── */
  .device-table { width: 100%; border-collapse: collapse; }
  .device-table th {
    font-family: var(--mono); font-size: 9px; color: var(--muted);
    letter-spacing: 1px; text-align: left;
    padding: 6px 10px; border-bottom: 1px solid var(--border);
    white-space: nowrap;
  }
  .device-table td { padding: 8px 10px; border-bottom: 1px solid #111; vertical-align: middle; }
  .device-table tr:last-child td { border-bottom: none; }
  .device-table tr:hover td { background: #0d1520; }

  .ied-name { font-family: var(--mono); font-size: 12px; color: var(--accent); }
  .type-badge {
    display: inline-block; font-size: 9px; padding: 1px 7px; border-radius: 10px;
    font-family: var(--mono); white-space: nowrap;
  }
  .type-substation { background: #0d2040; color: var(--accent); }
  .type-factory     { background: #201000; color: var(--warn); }
  .type-solar_pv    { background: #0a2010; color: var(--accent2); }
  .type-feeder      { background: #1a1a2e; color: #a070ff; }

  .endpoint-cell { font-family: var(--mono); font-size: 10px; color: var(--muted); max-width: 200px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .endpoint-cell.override { color: var(--warn); }
  .token-cell { font-family: var(--mono); font-size: 10px; color: var(--muted); }
  .token-set { color: var(--accent2); }

  .btn { font-family: var(--mono); font-size: 10px; padding: 3px 12px; border-radius: 2px; border: 1px solid; cursor: pointer; background: transparent; transition: all .15s; }
  .btn-edit  { border-color: var(--accent);  color: var(--accent);  }
  .btn-edit:hover  { background: var(--accent);  color: #000; }
  .btn-del   { border-color: var(--danger);  color: var(--danger);  }
  .btn-del:hover   { background: var(--danger);  color: #000; }
  .btn-save  { border-color: var(--accent2); color: var(--accent2); }
  .btn-save:hover  { background: var(--accent2); color: #000; }
  .btn-cancel{ border-color: var(--muted);   color: var(--muted);   }
  .btn-cancel:hover{ border-color: var(--text); color: var(--text); }
  .btn-add   { border-color: var(--accent2); color: var(--accent2); font-size: 11px; padding: 4px 16px; }
  .btn-add:hover   { background: var(--accent2); color: #000; }

  /* ── Inline Edit Row ── */
  .edit-row td { background: #0a1828 !important; padding: 12px 10px; }
  .edit-form { display: grid; grid-template-columns: repeat(auto-fill, minmax(200px, 1fr)); gap: 10px; }
  .form-group { display: flex; flex-direction: column; gap: 4px; }
  .form-label { font-family: var(--mono); font-size: 9px; color: var(--muted); letter-spacing: 1px; }
  .form-input {
    background: #060a10; border: 1px solid var(--border); color: var(--text);
    font-family: var(--mono); font-size: 11px;
    padding: 5px 8px; border-radius: 2px; outline: none; width: 100%;
    transition: border-color .15s;
  }
  .form-input:focus { border-color: var(--accent); }
  .form-input::placeholder { color: var(--muted); }
  .form-select {
    background: #060a10; border: 1px solid var(--border); color: var(--text);
    font-family: var(--mono); font-size: 11px;
    padding: 5px 8px; border-radius: 2px; outline: none; width: 100%;
  }
  .form-hint { font-size: 9px; color: var(--muted); }
  .edit-actions { display: flex; gap: 8px; margin-top: 10px; }

  /* ── Add Device Form ── */
  .add-form { display: grid; grid-template-columns: repeat(auto-fill, minmax(200px, 1fr)); gap: 12px; }
  .add-form .full-row { grid-column: 1 / -1; }
  .form-divider {
    font-family: var(--mono); font-size: 9px; color: var(--muted);
    letter-spacing: 2px; padding: 8px 0 4px;
    border-top: 1px solid var(--border); margin-top: 4px;
  }

  /* ── Toast ── */
  .toast-container { position: fixed; top: 20px; right: 20px; display: flex; flex-direction: column; gap: 8px; z-index: 9999; }
  .toast {
    font-family: var(--mono); font-size: 11px;
    padding: 8px 16px; border-radius: 3px; border-left: 3px solid;
    background: var(--panel); min-width: 240px;
    animation: slideIn .2s ease;
  }
  .toast-ok  { border-color: var(--accent2); color: var(--accent2); }
  .toast-err { border-color: var(--danger);  color: var(--danger); }
  @keyframes slideIn { from { transform: translateX(20px); opacity: 0; } to { transform: translateX(0); opacity: 1; } }

  ::-webkit-scrollbar { width: 4px; }
  ::-webkit-scrollbar-track { background: var(--bg); }
  ::-webkit-scrollbar-thumb { background: var(--border); border-radius: 2px; }
</style>
</head>
<body>

<div class="toast-container" id="toasts"></div>

<header>
  <div class="logo">SCADA<span>-SIM</span> &nbsp;|&nbsp; จัดการโรงไฟฟ้า</div>
  <nav class="nav">
    <a href="/">Dashboard</a>
    <a href="/manage" class="active">จัดการโรงไฟฟ้า</a>
  </nav>
</header>

<div class="page">

  <!-- ── อุปกรณ์ที่กำลัง Simulate ── -->
  <div class="section">
    <div class="section-header">
      <span class="section-title">▸ อุปกรณ์ที่กำลัง SIMULATE</span>
      <span id="device-count" style="font-family:var(--mono);font-size:10px;color:var(--muted)">— devices</span>
    </div>
    <div class="section-body" style="padding:0">
      <table class="device-table">
        <thead>
          <tr>
            <th>IED NAME</th>
            <th>TYPE</th>
            <th>PROJECT ID</th>
            <th>CONTRACT ID</th>
            <th>API ENDPOINT</th>
            <th>BEARER TOKEN</th>
            <th>ACTIONS</th>
          </tr>
        </thead>
        <tbody id="device-tbody"></tbody>
      </table>
    </div>
  </div>

  <!-- ── เพิ่มอุปกรณ์ใหม่ ── -->
  <div class="section">
    <div class="section-header">
      <span class="section-title">▸ เพิ่มอุปกรณ์ใหม่</span>
    </div>
    <div class="section-body">
      <div class="add-form" id="add-form">

        <div class="form-divider full-row">── ข้อมูล IEC 61850 ──</div>

        <div class="form-group">
          <label class="form-label">IED NAME *</label>
          <input class="form-input" id="add-ied" placeholder="PQM_SOLAR_02" />
        </div>
        <div class="form-group">
          <label class="form-label">LD NAME *</label>
          <input class="form-input" id="add-ld" placeholder="PVMS" />
        </div>
        <div class="form-group">
          <label class="form-label">DEVICE TYPE *</label>
          <select class="form-select" id="add-type">
            <option value="substation">Substation</option>
            <option value="feeder">Feeder</option>
            <option value="factory">Factory</option>
            <option value="solar_pv">Solar PV</option>
          </select>
        </div>
        <div class="form-group">
          <label class="form-label">DESCRIPTION</label>
          <input class="form-input" id="add-desc" placeholder="Rooftop Solar PV 200kWp" />
        </div>
        <div class="form-group">
          <label class="form-label">LOCATION</label>
          <input class="form-input" id="add-loc" placeholder="Roof - Inverter Room B" />
        </div>

        <div class="form-divider full-row">── พารามิเตอร์ไฟฟ้า ──</div>

        <div class="form-group">
          <label class="form-label">NOMINAL VOLTAGE (V) *</label>
          <input class="form-input" id="add-volt" type="number" placeholder="220" value="220" />
        </div>
        <div class="form-group">
          <label class="form-label">NOMINAL CURRENT (A) *</label>
          <input class="form-input" id="add-curr" type="number" placeholder="80" />
        </div>
        <div class="form-group">
          <label class="form-label">NOMINAL FREQ (Hz)</label>
          <input class="form-input" id="add-freq" type="number" placeholder="50" value="50" />
        </div>
        <div class="form-group">
          <label class="form-label">POWER FACTOR</label>
          <input class="form-input" id="add-pf" type="number" step="0.01" placeholder="0.90" value="0.90" />
        </div>

        <div class="form-divider full-row">── ข้อมูลโครงการ (TOR 1.2.5) ──</div>

        <div class="form-group">
          <label class="form-label">PROJECT ID *</label>
          <input class="form-input" id="add-proj" placeholder="PEA-DER-2024-004" />
        </div>
        <div class="form-group">
          <label class="form-label">CONTRACT ID (VSPP)</label>
          <input class="form-input" id="add-contract" placeholder="VSPP-2024-004 (ไม่บังคับ)" />
          <span class="form-hint">ว่างได้ถ้าไม่มีสัญญา VSPP</span>
        </div>

        <div class="form-divider full-row">── การเชื่อมต่อ DER API ──</div>

        <div class="form-group">
          <label class="form-label">API ENDPOINT</label>
          <input class="form-input" id="add-endpoint" placeholder="ว่าง = ใช้ค่า global" />
          <span class="form-hint">ระบุถ้าโรงไฟฟ้านี้ส่งไป URL อื่น</span>
        </div>
        <div class="form-group">
          <label class="form-label">API KEY</label>
          <input class="form-input" id="add-apikey" placeholder="ว่าง = ใช้ค่า global" />
        </div>
        <div class="form-group">
          <label class="form-label">BEARER TOKEN</label>
          <input class="form-input" id="add-token" placeholder="eyJ..." />
        </div>

        <div class="full-row" style="margin-top:4px">
          <button class="btn btn-add" onclick="addDevice()">+ เพิ่มอุปกรณ์</button>
        </div>

      </div>
    </div>
  </div>

</div><!-- .page -->

<script>
let globalConfig = {};

async function loadDevices() {
  const res = await fetch('/api/plant-config');
  const data = await res.json();
  globalConfig = data.global || {};
  renderDevices(data.devices || []);
  document.getElementById('device-count').textContent = (data.devices||[]).length + ' devices';
}

function renderDevices(devices) {
  const tbody = document.getElementById('device-tbody');
  tbody.innerHTML = devices.map(d => {
    const hasEndpoint = d.api_endpoint && d.api_endpoint.trim() !== '';
    const hasToken    = d.bearer_token && d.bearer_token !== '***';
    const effectiveEP = hasEndpoint ? d.api_endpoint : (globalConfig.api_endpoint || '—');
    const contractStr = d.contract_id || '<span style="color:var(--muted)">—</span>';
    return ` + "`" + `
      <tr id="row-${d.ied_name}">
        <td><div class="ied-name">${d.ied_name}</div><div style="font-size:10px;color:var(--muted)">${d.description||''}</div></td>
        <td><span class="type-badge type-${d.type}">${d.type}</span></td>
        <td style="font-family:var(--mono);font-size:11px">${d.project_id}</td>
        <td style="font-family:var(--mono);font-size:11px">${contractStr}</td>
        <td class="endpoint-cell ${hasEndpoint?'override':''}" title="${effectiveEP}">${effectiveEP}</td>
        <td class="token-cell ${hasToken?'token-set':''}">${hasToken ? '✓ ตั้งค่าแล้ว' : '—'}</td>
        <td style="white-space:nowrap;display:flex;gap:6px">
          <button class="btn btn-edit" onclick="openEdit('${d.ied_name}')">แก้ไข</button>
          <button class="btn btn-del"  onclick="removeDevice('${d.ied_name}')">ลบ</button>
        </td>
      </tr>` + "`" + `;
  }).join('');
}

function openEdit(iedName) {
  // Close any existing edit rows
  document.querySelectorAll('.edit-row').forEach(r => r.remove());
  document.querySelectorAll('tr[id^="row-"]').forEach(r => r.style.display = '');

  const row = document.getElementById('row-' + iedName);
  if (!row) return;

  fetch('/api/plant-config').then(r => r.json()).then(data => {
    const d = (data.devices || []).find(x => x.ied_name === iedName);
    if (!d) return;

    const editRow = document.createElement('tr');
    editRow.className = 'edit-row';
    editRow.id = 'edit-' + iedName;
    editRow.innerHTML = ` + "`" + `
      <td colspan="7">
        <div style="font-family:var(--mono);font-size:10px;color:var(--accent);margin-bottom:10px">แก้ไข: ${iedName}</div>
        <div class="edit-form">
          <div class="form-group">
            <label class="form-label">PROJECT ID *</label>
            <input class="form-input" id="e-proj-${iedName}" value="${d.project_id}" />
          </div>
          <div class="form-group">
            <label class="form-label">CONTRACT ID (VSPP)</label>
            <input class="form-input" id="e-contract-${iedName}" value="${d.contract_id||''}" placeholder="ว่างได้" />
          </div>
          <div class="form-group">
            <label class="form-label">API ENDPOINT</label>
            <input class="form-input" id="e-endpoint-${iedName}" value="${d.api_endpoint||''}" placeholder="ว่าง = ใช้ค่า global" />
          </div>
          <div class="form-group">
            <label class="form-label">API KEY</label>
            <input class="form-input" id="e-apikey-${iedName}" value="${d.api_key||''}" placeholder="ว่าง = ใช้ค่า global" />
          </div>
          <div class="form-group">
            <label class="form-label">BEARER TOKEN</label>
            <input class="form-input" id="e-token-${iedName}" value="${d.bearer_token||''}" placeholder="eyJ..." />
            <span class="form-hint">ถ้าแสดง *** ให้พิมพ์ token ใหม่ทับ</span>
          </div>
        </div>
        <div class="edit-actions">
          <button class="btn btn-save"   onclick="saveEdit('${iedName}')">บันทึก</button>
          <button class="btn btn-cancel" onclick="cancelEdit('${iedName}')">ยกเลิก</button>
        </div>
      </td>` + "`" + `;
    row.after(editRow);
  });
}

function cancelEdit(iedName) {
  const editRow = document.getElementById('edit-' + iedName);
  if (editRow) editRow.remove();
}

async function saveEdit(iedName) {
  const proj     = document.getElementById('e-proj-' + iedName)?.value.trim() || '';
  const contract = document.getElementById('e-contract-' + iedName)?.value.trim() || '';
  const endpoint = document.getElementById('e-endpoint-' + iedName)?.value.trim() || '';
  const apikey   = document.getElementById('e-apikey-' + iedName)?.value.trim() || '';
  const token    = document.getElementById('e-token-' + iedName)?.value.trim() || '';

  if (!proj) { toast('Project ID ต้องระบุ', 'err'); return; }

  const body = {
    project_id:   proj,
    contract_id:  contract || null,
    api_endpoint: endpoint,
    api_key:      apikey,
    bearer_token: token,
  };

  const res = await fetch('/api/plant-config/' + encodeURIComponent(iedName), {
    method: 'PUT',
    headers: {'Content-Type':'application/json'},
    body: JSON.stringify(body),
  });
  const data = await res.json();

  if (res.ok) {
    toast('บันทึก ' + iedName + ' สำเร็จ', 'ok');
    cancelEdit(iedName);
    loadDevices();
  } else {
    toast('Error: ' + (data.error || res.status), 'err');
  }
}

async function removeDevice(iedName) {
  if (!confirm('ลบ ' + iedName + ' ออกจาก simulation?\n(การ simulate จะหยุดสำหรับ device นี้ทันที)')) return;

  const res = await fetch('/api/devices/' + encodeURIComponent(iedName), { method: 'DELETE' });
  const data = await res.json();

  if (res.ok) {
    toast('ลบ ' + iedName + ' แล้ว', 'ok');
    loadDevices();
  } else {
    toast('Error: ' + (data.error || res.status), 'err');
  }
}

async function addDevice() {
  const ied      = document.getElementById('add-ied').value.trim();
  const ld       = document.getElementById('add-ld').value.trim();
  const type     = document.getElementById('add-type').value;
  const desc     = document.getElementById('add-desc').value.trim();
  const loc      = document.getElementById('add-loc').value.trim();
  const volt     = parseFloat(document.getElementById('add-volt').value) || 220;
  const curr     = parseFloat(document.getElementById('add-curr').value) || 0;
  const freq     = parseFloat(document.getElementById('add-freq').value) || 50;
  const pf       = parseFloat(document.getElementById('add-pf').value) || 0.90;
  const proj     = document.getElementById('add-proj').value.trim();
  const contract = document.getElementById('add-contract').value.trim();
  const endpoint = document.getElementById('add-endpoint').value.trim();
  const apikey   = document.getElementById('add-apikey').value.trim();
  const token    = document.getElementById('add-token').value.trim();

  if (!ied)  { toast('IED Name ต้องระบุ', 'err'); return; }
  if (!ld)   { toast('LD Name ต้องระบุ', 'err'); return; }
  if (!proj) { toast('Project ID ต้องระบุ', 'err'); return; }
  if (!curr) { toast('Nominal Current ต้องระบุ', 'err'); return; }

  const body = {
    ied_name:        ied,
    ld_name:         ld,
    description:     desc,
    location:        loc,
    type:            type,
    nominal_voltage: volt,
    nominal_current: curr,
    nominal_freq:    freq,
    power_factor:    pf,
    project_id:      proj,
    contract_id:     contract || null,
    api_endpoint:    endpoint,
    api_key:         apikey,
    bearer_token:    token,
  };

  const res = await fetch('/api/devices', {
    method: 'POST',
    headers: {'Content-Type':'application/json'},
    body: JSON.stringify(body),
  });
  const data = await res.json();

  if (res.ok) {
    toast('เพิ่ม ' + ied + ' สำเร็จ — simulation เริ่มในรอบ tick ถัดไป', 'ok');
    // Clear form
    ['add-ied','add-ld','add-desc','add-loc','add-curr','add-proj','add-contract','add-endpoint','add-apikey','add-token'].forEach(id => {
      document.getElementById(id).value = '';
    });
    document.getElementById('add-volt').value = '220';
    document.getElementById('add-freq').value = '50';
    document.getElementById('add-pf').value   = '0.90';
    loadDevices();
  } else {
    toast('Error: ' + (data.error || res.status), 'err');
  }
}

function toast(msg, type) {
  const el = document.createElement('div');
  el.className = 'toast toast-' + type;
  el.textContent = (type === 'ok' ? '✓ ' : '✗ ') + msg;
  document.getElementById('toasts').appendChild(el);
  setTimeout(() => el.remove(), 4000);
}

loadDevices();
</script>
</body>
</html>`
