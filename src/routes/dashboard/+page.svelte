<script lang="ts">
  type Status = 'new' | 'in_progress' | 'closed';
  type Enquiry = { id:number; name:string; email:string; company?:string; subject:string; message:string; status:Status; createdAt:string };
  const API_BASE_URL = 'https://nexora-api-7p2e.onrender.com';
  let tokenDraft = $state('');
  let token = $state('');
  let enquiries = $state<Enquiry[]>([]);
  let statusFilter = $state('all');
  let search = $state('');
  let loading = $state(false);
  let error = $state('');
  let notice = $state('');
  let signedIn = $state(false);
  let updating = $state<number|null>(null);

  const visible = $derived(enquiries.filter((item) => {
    const matchesStatus = statusFilter === 'all' || item.status === statusFilter;
    const query = search.trim().toLowerCase();
    const matchesQuery = !query || [item.name,item.email,item.company ?? '',item.subject,item.message].some((value) => value.toLowerCase().includes(query));
    return matchesStatus && matchesQuery;
  }));
  const newCount = $derived(enquiries.filter((item) => item.status === 'new').length);
  const progressCount = $derived(enquiries.filter((item) => item.status === 'in_progress').length);
  const closedCount = $derived(enquiries.filter((item) => item.status === 'closed').length);
  const total = $derived(enquiries.length);
  const maxBar = $derived(Math.max(newCount,progressCount,closedCount,1));

  async function signIn(event:SubmitEvent) {
    event.preventDefault();
    token = tokenDraft.trim();
    if (token) await refresh();
  }
  async function refresh() {
    loading = true; error = ''; notice = '';
    try {
      const response = await fetch(API_BASE_URL + '/api/v1/admin/enquiries', {headers:{Authorization:'Bearer '+token}});
      const payload = await response.json();
      if (!response.ok) throw new Error(payload.error || 'Could not load enquiries.');
      enquiries = Array.isArray(payload.data) ? payload.data : [];
      signedIn = true; tokenDraft = '';
    } catch (cause) {
      signedIn = false; token = '';
      error = cause instanceof Error ? cause.message : 'The API could not be reached.';
    } finally { loading = false; }
  }
  async function setStatus(id:number,status:Status) {
    updating = id; error=''; notice='';
    try {
      const response = await fetch(API_BASE_URL + '/api/v1/admin/enquiries/' + id, {
        method:'PATCH', headers:{Authorization:'Bearer '+token,'Content-Type':'application/json'},
        body:JSON.stringify({status})
      });
      const payload = await response.json();
      if (!response.ok) throw new Error(payload.error || 'Status update failed.');
      enquiries = enquiries.map((item) => item.id === id ? {...item,status} : item);
      notice = 'Enquiry updated successfully.';
    } catch(cause) { error = cause instanceof Error ? cause.message : 'Could not update enquiry.'; }
    finally { updating = null; }
  }
  function signOut() { token=''; tokenDraft=''; enquiries=[]; signedIn=false; error=''; notice=''; }
  function dateLabel(value:string) {
    const date = new Date(value);
    return Number.isNaN(date.getTime()) ? 'Date unavailable' : new Intl.DateTimeFormat('en-KE',{dateStyle:'medium',timeStyle:'short'}).format(date);
  }
  function exportCSV() {
    const rows = [['ID','Name','Email','Company','Subject','Status','Created','Message'],...visible.map((item)=>[String(item.id),item.name,item.email,item.company ?? '',item.subject,item.status,item.createdAt,item.message])];
    const csv = rows.map((row)=>row.map((cell)=>'"'+cell.replaceAll('"','""')+'"').join(',')).join('\r\n');
    const url = URL.createObjectURL(new Blob([csv],{type:'text/csv;charset=utf-8;'}));
    const link = document.createElement('a'); link.href=url; link.download='nexora-enquiries.csv'; link.click(); URL.revokeObjectURL(url);
  }
</script>

<svelte:head>
  <title>Workspace | Nexora Systems</title>
  <meta name="robots" content="noindex,nofollow" />
  <meta name="description" content="Private Nexora Systems enquiry and client relationship workspace." />
</svelte:head>

<div class="workspace">
  <aside class="sidebar">
    <a class="brand" href="/"><span class="mark">N<span>.</span></span><span>NEXORA<small>SYSTEMS</small></span></a>
    <p class="side-label">WORKSPACE</p>
    <a class="side-link active" href="/dashboard"><span>▦</span> Overview</a>
    <a class="side-link" href="/admin"><span>✉</span> Enquiries <i>{total}</i></a>
    <a class="side-link" href="/#products"><span>◇</span> Projects</a>
    <a class="side-link" href="/#services"><span>⌘</span> Services</a>
    <div class="sidebar-bottom"><span class="online-dot"></span> API-connected workspace</div>
  </aside>
  <main class="main">
    <header class="topbar">
      <div><p class="eyebrow">NEXORA / WORKSPACE</p><h1>Business overview</h1></div>
      {#if signedIn}<div class="top-actions"><button class="btn ghost" onclick={refresh} disabled={loading}>↻ Refresh</button><button class="btn ghost" onclick={signOut}>Sign out</button></div>{/if}
    </header>
    {#if !signedIn}
      <section class="login-card">
        <div class="login-icon">⌘</div><p class="eyebrow">PRIVATE ADMIN ACCESS</p><h2>Welcome to your workspace.</h2>
        <p>Use the private admin API token configured in your Render service. The token is kept in page memory only.</p>
        <form onsubmit={signIn}><label for="token">Admin API token</label><input id="token" type="password" bind:value={tokenDraft} autocomplete="current-password" placeholder="Paste your access token" required /><button class="btn primary" disabled={loading || !tokenDraft.trim()}>{loading?'Connecting…':'Open workspace →'}</button></form>
        {#if error}<p class="feedback error" role="alert">{error}</p>{/if}
        <p class="hint">If access is unavailable, confirm DATABASE_URL and ADMIN_API_TOKEN are configured on Render.</p>
      </section>
    {:else}
      <section class="welcome-row"><div><h2>Your client pipeline, at a glance.</h2><p>Live enquiry data returned by the Nexora Go API. Current view is limited to the latest 50 records.</p></div><button class="btn primary" onclick={exportCSV} disabled={visible.length===0}>↓ Export CSV</button></section>
      {#if error}<p class="feedback error" role="alert">{error}</p>{/if}
      {#if notice}<p class="feedback success" role="status">{notice}</p>{/if}
      <section class="metrics">
        <article class="metric"><span>Total enquiries <i>↗</i></span><strong>{total}</strong><small>Latest records returned</small></article>
        <article class="metric"><span>New requests <i class="blue">●</i></span><strong>{newCount}</strong><small>Awaiting first response</small></article>
        <article class="metric"><span>In progress <i class="amber">●</i></span><strong>{progressCount}</strong><small>Active conversations</small></article>
        <article class="metric"><span>Closed <i class="green">●</i></span><strong>{closedCount}</strong><small>Completed conversations</small></article>
      </section>
      <section class="content-grid">
        <article class="panel pipeline">
          <div class="panel-heading"><div><p class="eyebrow">PIPELINE</p><h3>Enquiry status</h3></div><span class="subtle">Latest {total}</span></div>
          <div class="bar-row"><div><span>New</span><b>{newCount}</b></div><div class="track"><span class="bar bluebar" style={'width:'+(newCount/maxBar*100)+'%'}></span></div></div>
          <div class="bar-row"><div><span>In progress</span><b>{progressCount}</b></div><div class="track"><span class="bar amberbar" style={'width:'+(progressCount/maxBar*100)+'%'}></span></div></div>
          <div class="bar-row"><div><span>Closed</span><b>{closedCount}</b></div><div class="track"><span class="bar greenbar" style={'width:'+(closedCount/maxBar*100)+'%'}></span></div></div>
          <p class="chart-note">Counts are calculated from the records currently loaded, not lifetime totals.</p>
        </article>
        <article class="panel quick-panel"><p class="eyebrow">QUICK ACTIONS</p><h3>Keep work moving.</h3><a href="/admin">Open full enquiry manager <span>↗</span></a><a href="/#contact">View public contact form <span>↗</span></a><a href="/#products">Review featured projects <span>↗</span></a><a href="/technology">Explore technology stack <span>↗</span></a></article>
      </section>
      <section class="panel table-panel">
        <div class="panel-heading"><div><p class="eyebrow">CUSTOMER RELATIONSHIPS</p><h3>Recent enquiries</h3></div><span class="subtle">{visible.length} shown</span></div>
        <div class="filters"><input aria-label="Search enquiries" placeholder="Search name, email or subject…" bind:value={search} /><select aria-label="Filter by status" bind:value={statusFilter}><option value="all">All statuses</option><option value="new">New</option><option value="in_progress">In progress</option><option value="closed">Closed</option></select></div>
        {#if loading}<p class="empty">Loading live enquiry data…</p>
        {:else if visible.length===0}<p class="empty">No matching enquiries. Try another search or refresh.</p>
        {:else}
          <div class="enquiry-table">
            {#each visible as item (item.id)}
              <article class="enquiry-row">
                <div class="avatar">{item.name.trim().charAt(0).toUpperCase() || '?'}</div>
                <div class="enquiry-main"><strong>{item.name}</strong><span>{item.company || item.email}</span><small>{item.subject} · {dateLabel(item.createdAt)}</small></div>
                <a class="email-link" href={'mailto:'+item.email}>Email</a>
                <select aria-label={'Change status for '+item.name} value={item.status} disabled={updating===item.id} onchange={(event)=>setStatus(item.id,event.currentTarget.value as Status)}><option value="new">New</option><option value="in_progress">In progress</option><option value="closed">Closed</option></select>
              </article>
            {/each}
          </div>
        {/if}
      </section>
    {/if}
    <footer>© {new Date().getFullYear()} Nexora Systems <span>Engineering what's next.</span></footer>
  </main>
</div>

<style>
  :global(body){margin:0;background:#080d18;color:#eef3fb;font-family:'DM Sans',Arial,sans-serif} :global(*){box-sizing:border-box}
  .workspace{min-height:100vh;display:grid;grid-template-columns:245px 1fr;background:radial-gradient(ellipse at 85% 0%,rgba(45,83,139,.14),transparent 32%),#080d18}
  .sidebar{position:sticky;top:0;height:100vh;padding:30px 18px;border-right:1px solid rgba(169,190,222,.12);display:flex;flex-direction:column;background:rgba(9,15,27,.86)}
  .brand{display:flex;align-items:center;gap:12px;color:#f4f7fc;font:800 13px Manrope,Arial;letter-spacing:.13em;text-decoration:none;padding:0 10px}.mark{font-size:27px;letter-spacing:-.1em}.mark span{color:#5eead4}.brand small{display:block;color:#8292aa;font-size:9px;letter-spacing:.3em;margin-top:4px}
  .side-label,.eyebrow{font-size:10px;letter-spacing:.19em;color:#5eead4;font-weight:800}.side-label{margin:55px 10px 14px;color:#66758d}.side-link{padding:12px 11px;border-radius:8px;color:#9eabc0;font-size:13px;text-decoration:none;display:flex;align-items:center;gap:12px;margin:2px 0}.side-link span{font-size:17px}.side-link.active,.side-link:hover{background:rgba(118,169,255,.1);color:#eaf2ff}.side-link i{font-style:normal;margin-left:auto;color:#9bc0ff;font-size:11px}.sidebar-bottom{margin-top:auto;padding:13px 10px;color:#8492a8;font-size:11px;border-top:1px solid rgba(169,190,222,.1)}.online-dot{display:inline-block;width:7px;height:7px;background:#5eead4;border-radius:50%;margin-right:8px}
  .main{width:min(1250px,100%);padding:38px clamp(22px,4vw,58px) 20px;margin:0 auto}.topbar,.top-actions,.welcome-row,.panel-heading{display:flex;justify-content:space-between;align-items:center;gap:16px}.eyebrow{margin:0 0 8px}.topbar h1{font:800 clamp(28px,3vw,38px)/1.1 Manrope,Arial;letter-spacing:-.05em;margin:0}.top-actions{justify-content:flex-end}.btn{border:0;border-radius:8px;padding:11px 15px;font-size:12px;font-weight:800;cursor:pointer}.btn:disabled{opacity:.5;cursor:not-allowed}.ghost{color:#d6e1f2;border:1px solid rgba(169,190,222,.17);background:rgba(255,255,255,.035)}.primary{color:#07101e;background:#9bc0ff}.welcome-row{margin:42px 0 22px;align-items:end}.welcome-row h2{font:700 21px Manrope;margin:0 0 7px}.welcome-row p{color:#8f9db2;font-size:12px;margin:0;line-height:1.6}
  .metrics{display:grid;grid-template-columns:repeat(4,1fr);gap:14px}.metric,.panel{border:1px solid rgba(169,190,222,.13);border-radius:12px;background:rgba(16,24,39,.78)}.metric{padding:20px}.metric>span{display:flex;justify-content:space-between;color:#a3b0c4;font-size:11px}.metric i{font-style:normal;color:#7f91aa}.metric i.blue{color:#76a9ff}.metric i.amber{color:#f3c16e}.metric i.green{color:#5eead4}.metric strong{display:block;font:800 34px Manrope;margin:15px 0 5px}.metric small{color:#74839a;font-size:10px}
  .content-grid{display:grid;grid-template-columns:1.1fr .9fr;gap:14px;margin-top:14px}.panel{padding:22px}.panel-heading{margin-bottom:24px}.panel-heading h3,.quick-panel h3{font:700 17px Manrope;margin:0}.panel-heading .eyebrow{margin-bottom:7px}.subtle{color:#77869d;font-size:11px}.bar-row{margin:19px 0}.bar-row>div:first-child{display:flex;justify-content:space-between;color:#a9b6c9;font-size:12px;margin-bottom:9px}.bar-row b{color:#e5edf9}.track{height:7px;background:#202d41;border-radius:99px;overflow:hidden}.bar{display:block;height:100%;border-radius:99px}.bluebar{background:#76a9ff}.amberbar{background:#f3c16e}.greenbar{background:#5eead4}.chart-note{color:#6e7e95;font-size:10px;line-height:1.5;margin:24px 0 0}.quick-panel h3{margin:0 0 17px}.quick-panel>a{display:flex;justify-content:space-between;padding:12px 0;border-top:1px solid rgba(169,190,222,.1);color:#b7c6dc;text-decoration:none;font-size:12px}.quick-panel>a span{color:#5eead4}
  .table-panel{margin-top:14px}.filters{display:flex;gap:10px;margin-bottom:12px}.filters input,.filters select,.enquiry-row select{border:1px solid rgba(169,190,222,.17);border-radius:7px;background:#0b1423;color:#dbe5f4;padding:10px 12px;font:12px 'DM Sans',Arial}.filters input{flex:1;min-width:0}.filters select{min-width:145px}.enquiry-row{display:flex;align-items:center;gap:13px;padding:15px 0;border-top:1px solid rgba(169,190,222,.1)}.avatar{width:36px;height:36px;flex:0 0 36px;border-radius:10px;background:rgba(118,169,255,.13);color:#a9caff;display:grid;place-items:center;font-weight:800}.enquiry-main{display:grid;gap:4px;min-width:0;flex:1}.enquiry-main strong{font-size:12px}.enquiry-main span,.enquiry-main small{font-size:10px;color:#8a9ab1;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.email-link{color:#9bc0ff;text-decoration:none;font-size:11px}.enquiry-row select{width:130px}.empty{padding:32px 8px;text-align:center;color:#8493aa;font-size:12px}.login-card{width:min(480px,100%);margin:10vh auto;padding:36px;border:1px solid rgba(169,190,222,.15);border-radius:16px;background:rgba(16,24,39,.9)}.login-icon{width:44px;height:44px;border-radius:12px;display:grid;place-items:center;background:rgba(94,234,212,.1);color:#5eead4;font-size:23px;margin-bottom:25px}.login-card h2{font:800 26px Manrope;margin:8px 0}.login-card>p:not(.eyebrow){color:#94a3b8;font-size:13px;line-height:1.7}.login-card form{display:grid;gap:10px;margin-top:24px}.login-card label{font-size:12px;color:#cbd5e1}.login-card input{padding:13px;border:1px solid rgba(169,190,222,.2);border-radius:8px;background:#0b1423;color:white}.hint{font-size:10px!important;color:#73839b!important;margin-top:18px}.feedback{padding:12px;border-radius:8px;font-size:12px}.error{color:#fecaca;background:rgba(185,28,28,.15)}.success{color:#a7f3d0;background:rgba(5,150,105,.14)}footer{display:flex;justify-content:space-between;color:#66758d;font-size:10px;padding:28px 0 5px}footer span{color:#8392a8}
  @media(max-width:900px){.workspace{grid-template-columns:1fr}.sidebar{position:static;height:auto;padding:15px 20px;flex-direction:row;align-items:center;border-right:0;border-bottom:1px solid rgba(169,190,222,.12)}.side-label,.sidebar-bottom,.side-link:not(.active){display:none}.side-link.active{margin-left:auto}.main{padding-top:25px}.metrics{grid-template-columns:repeat(2,1fr)}}
  @media(max-width:620px){.welcome-row,.topbar{align-items:flex-start;flex-direction:column}.content-grid{grid-template-columns:1fr}.metrics{gap:8px}.metric{padding:14px}.metric strong{font-size:28px}.filters{flex-direction:column}.enquiry-row{flex-wrap:wrap}.enquiry-main{min-width:calc(100% - 55px)}.enquiry-row select{margin-left:auto}footer{gap:8px;flex-direction:column}.login-card{padding:25px}}
</style>