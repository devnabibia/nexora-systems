<script lang="ts">
  const API_BASE_URL = 'https://nexora-api-7p2e.onrender.com';

  type EnquiryNote = { id: number; enquiryId: number; note: string; createdAt: string };
  type EnquiryReminder = { id: number; enquiryId: number; title: string; dueAt: string; completed: boolean; createdAt: string };

  type Client = { id: number; name: string; email: string; company?: string; createdAt: string; enquiryCount: number };

  type AdminOverview = {
    totalEnquiries: number;
    newEnquiries: number;
    inProgressEnquiries: number;
    closedEnquiries: number;
    totalClients: number;
    recentEnquiries: Enquiry[];
    upcomingReminders: { id: number; enquiryId: number; title: string; dueAt: string; enquirySubject: string; clientName: string }[];
  };

  type Enquiry = {
    id: number;
    clientId?: number;
    name: string;
    email: string;
    company?: string;
    subject: string;
    message: string;
    status: 'new' | 'in_progress' | 'closed';
    createdAt: string;
  };

  let tokenDraft = $state('');
  let token = $state('');
  let enquiries = $state<Enquiry[]>([]);
  let overview = $state<AdminOverview | null>(null);
  let clients = $state<Client[]>([]);
  let showClients = $state(false);
  let convertingID = $state<number | null>(null);
  let filter = $state('all');
  let search = $state('');
  let loading = $state(false);
  let updatingID = $state<number | null>(null);
  let error = $state('');
  let notice = $state('');
  let authenticated = $state(false);
  let expandedNotesID = $state<number | null>(null);
  let loadingNotesID = $state<number | null>(null);
  let savingNoteID = $state<number | null>(null);
  let notesByEnquiry = $state<Record<number, EnquiryNote[]>>({});
  let noteDrafts = $state<Record<number, string>>({});
  let remindersByEnquiry = $state<Record<number, EnquiryReminder[]>>({});
  let reminderTitles = $state<Record<number, string>>({});
  let reminderDueDates = $state<Record<number, string>>({});
  let savingReminderID = $state<number | null>(null);

  const visibleEnquiries = $derived(enquiries.filter((item) => {
    const query = search.trim().toLowerCase();
    return !query || [item.name, item.email, item.company ?? '', item.subject, item.message]
      .some((value) => value.toLowerCase().includes(query));
  }));

  const newCount = $derived(enquiries.filter((item) => item.status === 'new').length);
  const progressCount = $derived(enquiries.filter((item) => item.status === 'in_progress').length);
  const closedCount = $derived(enquiries.filter((item) => item.status === 'closed').length);

  async function signIn(event: SubmitEvent) {
    event.preventDefault();
    if (!tokenDraft.trim()) return;
    token = tokenDraft.trim();
    await loadEnquiries();
  }

  async function loadOverview() {
    try {
      const response = await fetch(API_BASE_URL + '/api/v1/admin/overview', { headers: { Authorization: 'Bearer ' + token } });
      const payload = await response.json();
      if (!response.ok) throw new Error(payload.error ?? 'Could not load dashboard overview.');
      overview = payload.data as AdminOverview;
    } catch (cause) {
      error = cause instanceof Error ? cause.message : 'Could not load dashboard overview.';
    }
  }

  async function loadEnquiries() {
    loading = true;
    error = '';
    notice = '';
    try {
      const suffix = filter === 'all' ? '' : `?status=${encodeURIComponent(filter)}`;
      const response = await fetch(`${API_BASE_URL}/api/v1/admin/enquiries${suffix}`, {
        headers: { Authorization: `Bearer ${token}` }
      });
      const payload = await response.json();
      if (response.status === 401) throw new Error('That admin token was not accepted.');
      if (!response.ok) throw new Error(payload.error ?? 'Could not load enquiries.');
      enquiries = Array.isArray(payload.data) ? payload.data : [];
      authenticated = true;
      tokenDraft = '';
      await loadOverview();
    } catch (cause) {
      authenticated = false;
      token = '';
      error = cause instanceof Error ? cause.message : 'Could not connect to the lead service.';
    } finally {
      loading = false;
    }
  }

  async function loadClients() {
    try {
      const response = await fetch(API_BASE_URL + '/api/v1/admin/clients', { headers: { Authorization: 'Bearer ' + token } });
      const payload = await response.json();
      if (!response.ok) throw new Error(payload.error ?? 'Could not load clients.');
      clients = Array.isArray(payload.data) ? payload.data : [];
    } catch (cause) { error = cause instanceof Error ? cause.message : 'Could not load clients.'; }
  }

  async function convertToClient(enquiry: Enquiry) {
    convertingID = enquiry.id; error = ''; notice = '';
    try {
      const response = await fetch(API_BASE_URL + '/api/v1/admin/enquiries/' + enquiry.id + '/convert', {
        method: 'POST', headers: { Authorization: 'Bearer ' + token }
      });
      const payload = await response.json();
      if (!response.ok) throw new Error(payload.error ?? 'Could not convert this enquiry.');
      enquiries = enquiries.map((item) => item.id === enquiry.id ? { ...item, clientId: payload.data.id } : item);
      await loadClients();
      notice = enquiry.name + ' is now in your client directory.';
    } catch (cause) { error = cause instanceof Error ? cause.message : 'Could not convert enquiry.'; }
    finally { convertingID = null; }
  }

  async function changeStatus(id: number, status: Enquiry['status']) {
    updatingID = id;
    error = '';
    notice = '';
    try {
      const response = await fetch(`${API_BASE_URL}/api/v1/admin/enquiries/${id}`, {
        method: 'PATCH',
        headers: {
          Authorization: `Bearer ${token}`,
          'Content-Type': 'application/json'
        },
        body: JSON.stringify({ status })
      });
      const payload = await response.json();
      if (!response.ok) throw new Error(payload.error ?? 'Could not update this enquiry.');
      notice = 'Enquiry status updated.';
      await loadEnquiries();
    } catch (cause) {
      error = cause instanceof Error ? cause.message : 'Could not update the enquiry.';
    } finally {
      updatingID = null;
    }
  }

  async function toggleNotes(id: number) {
    if (expandedNotesID === id) { expandedNotesID = null; return; }
    expandedNotesID = id;
    if (notesByEnquiry[id] && remindersByEnquiry[id]) return;
    loadingNotesID = id;
    try {
      const response = await fetch(API_BASE_URL + '/api/v1/admin/enquiries/' + id + '/notes', { headers: { Authorization: 'Bearer ' + token } });
      const payload = await response.json();
      if (!response.ok) throw new Error(payload.error ?? 'Could not load follow-up notes.');
      notesByEnquiry[id] = Array.isArray(payload.data) ? payload.data : [];
      const reminderResponse = await fetch(API_BASE_URL + '/api/v1/admin/enquiries/' + id + '/reminders', { headers: { Authorization: 'Bearer ' + token } });
      const reminderPayload = await reminderResponse.json();
      if (!reminderResponse.ok) throw new Error(reminderPayload.error ?? 'Could not load reminders.');
      remindersByEnquiry[id] = Array.isArray(reminderPayload.data) ? reminderPayload.data : [];
    } catch (cause) { error = cause instanceof Error ? cause.message : 'Could not load follow-up notes.'; }
    finally { loadingNotesID = null; }
  }

  async function addNote(id: number) {
    const note = (noteDrafts[id] ?? '').trim();
    if (!note || note.length > 2000) return;
    savingNoteID = id; error = '';
    try {
      const response = await fetch(API_BASE_URL + '/api/v1/admin/enquiries/' + id + '/notes', { method: 'POST', headers: { Authorization: 'Bearer ' + token, 'Content-Type': 'application/json' }, body: JSON.stringify({ note }) });
      const payload = await response.json();
      if (!response.ok) throw new Error(payload.error ?? 'Could not save this note.');
      notesByEnquiry[id] = [payload.data as EnquiryNote, ...(notesByEnquiry[id] ?? [])];
      noteDrafts[id] = ''; notice = 'Follow-up note saved.';
    } catch (cause) { error = cause instanceof Error ? cause.message : 'Could not save this note.'; }
    finally { savingNoteID = null; }
  }
  async function addReminder(id: number) {
    const title = (reminderTitles[id] ?? '').trim();
    const dueValue = reminderDueDates[id] ?? '';
    const dueDate = new Date(dueValue);
    if (!title || !dueValue || title.length > 160 || Number.isNaN(dueDate.getTime())) {
      error = 'Enter a reminder title and a valid due date.';
      return;
    }
    savingReminderID = id; error = '';
    try {
      const response = await fetch(API_BASE_URL + '/api/v1/admin/enquiries/' + id + '/reminders', { method: 'POST', headers: { Authorization: 'Bearer ' + token, 'Content-Type': 'application/json' }, body: JSON.stringify({ title, dueAt: dueDate.toISOString() }) });
      const payload = await response.json();
      if (!response.ok) throw new Error(payload.error ?? 'Could not save reminder.');
      remindersByEnquiry[id] = [...(remindersByEnquiry[id] ?? []), payload.data as EnquiryReminder].sort((a,b) => a.dueAt.localeCompare(b.dueAt));
      reminderTitles[id] = ''; reminderDueDates[id] = ''; notice = 'Follow-up reminder saved.';
    } catch (cause) { error = cause instanceof Error ? cause.message : 'Could not save reminder.'; }
    finally { savingReminderID = null; }
  }

  async function completeReminder(enquiryID: number, reminder: EnquiryReminder) {
    const completed = !reminder.completed;
    try {
      const response = await fetch(API_BASE_URL + '/api/v1/admin/enquiries/' + enquiryID + '/reminders/' + reminder.id, { method: 'PATCH', headers: { Authorization: 'Bearer ' + token, 'Content-Type': 'application/json' }, body: JSON.stringify({ completed }) });
      const payload = await response.json();
      if (!response.ok) throw new Error(payload.error ?? 'Could not update reminder.');
      remindersByEnquiry[enquiryID] = (remindersByEnquiry[enquiryID] ?? []).map((item) => item.id === reminder.id ? { ...item, completed } : item);
      notice = completed ? 'Reminder marked complete.' : 'Reminder reopened.';
    } catch (cause) { error = cause instanceof Error ? cause.message : 'Could not update reminder.'; }
  }
  function signOut() {
    token = '';
    tokenDraft = '';
    enquiries = [];
    overview = null;
    clients = [];
    showClients = false;
    notesByEnquiry = {};
    remindersByEnquiry = {};
    reminderTitles = {};
    reminderDueDates = {};
    noteDrafts = {};
    expandedNotesID = null;
    authenticated = false;
    error = '';
    notice = '';
  }

  function formatDate(value: string) {
    const date = new Date(value);
    if (Number.isNaN(date.getTime())) return 'Date unavailable';
    return new Intl.DateTimeFormat('en-KE', { dateStyle: 'medium', timeStyle: 'short' }).format(date);
  }

  function exportCSV() {
    const safeCell = (value: string) => {
      const safe = value.length > 0 && ['=', '+', '-', '@', '\t', '\r'].includes(value[0]) ? "'" + value : value;
      return '"' + safe.replaceAll('"', '""') + '"';
    };
    const rows = [['ID','Name','Email','Company','Subject','Status','Created','Message'], ...visibleEnquiries.map((item) => [String(item.id),item.name,item.email,item.company ?? '',item.subject,item.status,item.createdAt,item.message])];
    const csv = rows.map((row) => row.map(safeCell).join(',')).join('\\r\\n');
    const url = URL.createObjectURL(new Blob([csv], { type: 'text/csv;charset=utf-8;' }));
    const link = document.createElement('a'); link.href = url; link.download = 'nexora-enquiries.csv'; link.click(); URL.revokeObjectURL(url);
  }
</script>

<svelte:head>
  <title>Enquiry dashboard — Nexora Systems</title>
  <meta name="robots" content="noindex, nofollow" />
  <meta name="description" content="Private Nexora Systems customer enquiry management." />
</svelte:head>

<div class="admin-shell">
  <header class="admin-header">
    <a class="brand" href="/" aria-label="Nexora Systems home">
      <span class="brand-symbol">N<span>.</span></span>
      <span class="brand-name">NEXORA <small>SYSTEMS</small></span>
    </a>
    {#if authenticated}
      <button class="quiet-button" onclick={signOut}>Sign out</button>
    {/if}
  </header>

  <main class="admin-main">
    {#if !authenticated}
      <section class="login-panel">
        <p class="eyebrow">PRIVATE WORKSPACE</p>
        <h1>Enquiry dashboard</h1>
        <p class="intro">Sign in with your admin access token to review and manage customer enquiries.</p>
        <form onsubmit={signIn}>
          <label for="admin-token">Admin access token</label>
          <input id="admin-token" type="password" bind:value={tokenDraft} autocomplete="current-password" placeholder="Enter your private token" required />
          <button class="primary-button" type="submit" disabled={loading || !tokenDraft.trim()}>
            {loading ? 'Connecting…' : 'Open dashboard'}
          </button>
        </form>
        {#if error}<p class="feedback error" role="alert">{error}</p>{/if}
        <p class="security-note">Your token stays in this page's memory and is cleared when you sign out or close the page.</p>
      </section>
    {:else}
      <div class="page-heading">
        <div>
          <p class="eyebrow">CUSTOMER RELATIONSHIPS</p>
          <h1>{showClients ? 'Clients' : 'Enquiries'}</h1>
          <p class="intro">{showClients ? 'A directory of customers converted from your enquiries.' : 'Review incoming requests and keep each conversation moving.'}</p>
        </div>
        <div class="heading-actions">
          <button class="quiet-button" onclick={() => { showClients = !showClients; if (showClients) loadClients(); else loadEnquiries(); }}>{showClients ? 'View enquiries' : 'Client directory (' + clients.length + ')'}</button>
          <button class="quiet-button" onclick={showClients ? loadClients : loadEnquiries} disabled={loading}>{loading ? 'Refreshing…' : '↻ Refresh'}</button>
        </div>
      </div>

      {#if !showClients}
      {#if overview}
        <section class="workspace-overview" aria-label="Workspace overview">
          <div class="overview-title"><div><p class="eyebrow">AT A GLANCE</p><h2>Workspace overview</h2></div><span>Live from your database</span></div>
          <div class="overview-metrics">
            <article><span>Total enquiries</span><strong>{overview.totalEnquiries}</strong><small>All recorded requests</small></article>
            <article><span>New enquiries</span><strong>{overview.newEnquiries}</strong><small>Awaiting first action</small></article>
            <article><span>In progress</span><strong>{overview.inProgressEnquiries}</strong><small>Currently being handled</small></article>
            <article><span>Clients</span><strong>{overview.totalClients}</strong><small>Converted relationships</small></article>
          </div>
          <div class="overview-columns">
            <section class="overview-panel"><h3>Recent enquiries</h3>
              {#if overview.recentEnquiries.length === 0}<p class="overview-empty">Your latest enquiries will appear here.</p>
              {:else}{#each overview.recentEnquiries as item (item.id)}
                <div class="overview-row"><div><strong>{item.name}</strong><span>{item.subject}</span></div><small>{formatDate(item.createdAt)}</small></div>
              {/each}{/if}
            </section>
            <section class="overview-panel"><h3>Upcoming follow-ups</h3>
              {#if overview.upcomingReminders.length === 0}<p class="overview-empty">No pending reminders. You are all caught up.</p>
              {:else}{#each overview.upcomingReminders as item (item.id)}
                <div class="overview-row"><div><strong>{item.title}</strong><span>{item.clientName} · {item.enquirySubject}</span></div><small>{formatDate(item.dueAt)}</small></div>
              {/each}{/if}
            </section>
          </div>
        </section>
      {/if}
      <section class="status-summary" aria-label="Enquiry status summary">
        <article><span>New</span><strong>{newCount}</strong></article>
        <article><span>In progress</span><strong>{progressCount}</strong></article>
        <article><span>Closed</span><strong>{closedCount}</strong></article>
      </section>

      {/if}
      {#if showClients}
        <section class="client-directory">
          {#if clients.length === 0}
            <div class="empty-state"><h2>No clients yet</h2><p>Convert a qualified enquiry to create the first client record.</p></div>
          {:else}
            <div class="client-list">
              {#each clients as client (client.id)}
                <article class="client-card">
                  <div><h2>{client.name}</h2><p>{client.company || 'Individual client'}</p><a href={'mailto:' + client.email}>{client.email}</a></div>
                  <span>{client.enquiryCount} {client.enquiryCount === 1 ? 'enquiry' : 'enquiries'}</span>
                </article>
              {/each}
            </div>
          {/if}
        </section>
      {:else}
      <div class="toolbar">
        <label for="enquiry-search">Search</label>
        <input id="enquiry-search" class="search-input" type="search" bind:value={search} placeholder="Name, email, company, subject or message…" />
        <label for="status-filter">Status</label>
        <select id="status-filter" bind:value={filter} onchange={loadEnquiries}>
          <option value="all">All enquiries</option>
          <option value="new">New</option>
          <option value="in_progress">In progress</option>
          <option value="closed">Closed</option>
        </select>
        <span class="count">{visibleEnquiries.length} of {enquiries.length}</span>
        <button class="quiet-button export-button" onclick={exportCSV} disabled={visibleEnquiries.length === 0}>↓ Export CSV</button>
      </div>

      {#if error}<p class="feedback error" role="alert">{error}</p>{/if}
      {#if notice}<p class="feedback success" role="status">{notice}</p>{/if}

      {#if loading && enquiries.length === 0}
        <div class="empty-state">Loading enquiries…</div>
      {:else if visibleEnquiries.length === 0}
        <div class="empty-state">
          <span class="empty-icon">✳</span>
          <h2>No enquiries here yet</h2>
          <p>{enquiries.length === 0 ? 'New customer messages will appear here when they arrive.' : 'Try a different search or status filter.'}</p>
        </div>
      {:else}
        <div class="enquiry-list">
          {#each visibleEnquiries as enquiry (enquiry.id)}
            <article class="enquiry-card">
              <div class="card-top">
                <div>
                  <span class="enquiry-id">ENQ-{String(enquiry.id).padStart(4, '0')}</span>
                  <h2>{enquiry.subject}</h2>
                  <p class="client">{enquiry.name}{#if enquiry.company} <span>·</span> {enquiry.company}{/if}</p>
                </div>
                <span class:status-new={enquiry.status === 'new'} class:status-progress={enquiry.status === 'in_progress'} class:status-closed={enquiry.status === 'closed'} class="status-pill">
                  {enquiry.status.replace('_', ' ')}
                </span>
              </div>
              <p class="message">{enquiry.message}</p>
              <div class="card-footer">
                <div class="contact-meta">
                  <a href={'mailto:' + enquiry.email}>{enquiry.email}</a>
                  <span>{formatDate(enquiry.createdAt)}</span>
                </div>
                <label class="status-control">
                  <span>Update status</span>
                  <select
                    aria-label={'Update status for enquiry ' + enquiry.id}
                    value={enquiry.status}
                    disabled={updatingID === enquiry.id}
                    onchange={(event) => changeStatus(enquiry.id, event.currentTarget.value as Enquiry['status'])}
                  >
                    <option value="new">New</option>
                    <option value="in_progress">In progress</option>
                    <option value="closed">Closed</option>
                  </select>
                </label>
              </div>
              <div class="notes-toggle-row">
                {#if enquiry.clientId}
                  <span class="converted-label">✓ Client record created</span>
                {:else}
                  <button class="notes-toggle" type="button" onclick={() => convertToClient(enquiry)} disabled={convertingID === enquiry.id}>
                    {convertingID === enquiry.id ? 'Converting…' : 'Convert to client'}
                  </button>
                {/if}
              </div>
              <div class="notes-toggle-row">
                <button class="notes-toggle" type="button" onclick={() => toggleNotes(enquiry.id)}>
                  {expandedNotesID === enquiry.id ? 'Hide follow-up notes' : 'Follow-up notes'}
                  <span>{notesByEnquiry[enquiry.id]?.length ?? ''}</span>
                </button>
              </div>
              {#if expandedNotesID === enquiry.id}
                <section class="notes-panel" aria-label="Follow-up notes">
                  {#if loadingNotesID === enquiry.id}
                    <p class="notes-empty">Loading notes…</p>
                  {:else}
                    <form class="note-form" onsubmit={(event) => { event.preventDefault(); addNote(enquiry.id); }}>
                      <label for={'note-' + enquiry.id}>Add an internal follow-up note</label>
                      <textarea id={'note-' + enquiry.id} bind:value={noteDrafts[enquiry.id]} maxlength="2000" rows="3" placeholder="Record a call, next step or customer update…" required></textarea>
                      <div class="note-form-footer">
                        <span>{(noteDrafts[enquiry.id] ?? '').length}/2000</span>
                        <button class="primary-button" type="submit" disabled={savingNoteID === enquiry.id || !(noteDrafts[enquiry.id] ?? '').trim()}>
                          {savingNoteID === enquiry.id ? 'Saving…' : 'Save note'}
                        </button>
                      </div>
                    </form>
                    <div class="note-list">
                      {#each notesByEnquiry[enquiry.id] ?? [] as note (note.id)}
                        <article class="note-item"><p>{note.note}</p><time>{formatDate(note.createdAt)}</time></article>
                      {:else}
                        <p class="notes-empty">No follow-up notes yet.</p>
                      {/each}
                    </div>
                    <div class="reminder-section">
                      <div class="reminder-heading"><strong>Follow-up reminders</strong><span>Plan your next action</span></div>
                      <form class="reminder-form" onsubmit={(event) => { event.preventDefault(); addReminder(enquiry.id); }}>
                        <label for={'reminder-title-' + enquiry.id}>Reminder
                          <input id={'reminder-title-' + enquiry.id} bind:value={reminderTitles[enquiry.id]} maxlength="160" placeholder="e.g. Send project proposal" required />
                        </label>
                        <label for={'reminder-date-' + enquiry.id}>Due date and time
                          <input id={'reminder-date-' + enquiry.id} type="datetime-local" bind:value={reminderDueDates[enquiry.id]} required />
                        </label>
                        <button class="primary-button" type="submit" disabled={savingReminderID === enquiry.id || !(reminderTitles[enquiry.id] ?? '').trim() || !reminderDueDates[enquiry.id]}>
                          {savingReminderID === enquiry.id ? 'Saving…' : 'Add reminder'}
                        </button>
                      </form>
                      <div class="reminder-list">
                        {#each remindersByEnquiry[enquiry.id] ?? [] as reminder (reminder.id)}
                          <div class:overdue={!reminder.completed && new Date(reminder.dueAt).getTime() < Date.now()} class:completed={reminder.completed} class="reminder-item">
                            <div><strong>{reminder.title}</strong><time>{formatDate(reminder.dueAt)}</time></div>
                            <button class="reminder-complete" type="button" onclick={() => completeReminder(enquiry.id, reminder)}>{reminder.completed ? 'Reopen' : 'Mark done'}</button>
                          </div>
                        {:else}
                          <p class="notes-empty">No reminders scheduled.</p>
                        {/each}
                      </div>
                    </div>
                  {/if}
                </section>
              {/if}
            </article>
          {/each}
        </div>
      {/if}
      {/if}
    {/if}
  </main>
</div>

<style>
  :global(body) { margin: 0; background: #080d18; color: #f3f6fc; font-family: 'DM Sans', Arial, sans-serif; }
  :global(*) { box-sizing: border-box; }
  .admin-shell { min-height: 100vh; background: radial-gradient(ellipse at 80% 0%, rgba(45, 83, 139, .18), transparent 38%), #080d18; }
  .admin-header { height: 82px; padding: 0 max(24px, calc((100vw - 1120px) / 2)); display: flex; align-items: center; justify-content: space-between; border-bottom: 1px solid rgba(169,190,222,.12); }
  .brand { display: inline-flex; align-items: center; gap: 12px; color: #f5f7fc; text-decoration: none; }
  .brand-symbol { font: 800 28px/1 Manrope, Arial, sans-serif; letter-spacing: -.09em; }
  .brand-symbol span { color: #65e4d0; }
  .brand-name { font: 800 13px/1.1 Manrope, Arial, sans-serif; letter-spacing: .16em; }
  .brand-name small { display: block; margin-top: 4px; color: #91a0b8; font-size: 9px; letter-spacing: .32em; }
  .admin-main { width: min(920px, calc(100% - 40px)); margin: 0 auto; padding: 72px 0 100px; }
  .login-panel { max-width: 440px; margin: 7vh auto; padding: 38px; border: 1px solid rgba(169,190,222,.15); border-radius: 18px; background: rgba(16,24,39,.9); box-shadow: 0 24px 80px rgba(0,0,0,.2); }
  .eyebrow { color: #5eead4; font-size: 11px; font-weight: 800; letter-spacing: .2em; }
  h1 { margin: 12px 0; font: 800 clamp(32px,5vw,48px)/1.08 Manrope, Arial, sans-serif; letter-spacing: -.05em; }
  .intro { color: #9aa7bb; line-height: 1.7; }
  form { display: grid; gap: 12px; margin-top: 28px; }
  label { color: #cbd5e1; font-size: 13px; font-weight: 700; }
  input, select { width: 100%; border: 1px solid rgba(169,190,222,.2); border-radius: 8px; padding: 12px 14px; color: #eef3fb; background: #0b1321; outline: none; }
  input:focus, select:focus { border-color: #76a9ff; box-shadow: 0 0 0 3px rgba(118,169,255,.12); }
  .primary-button, .quiet-button { border: 0; border-radius: 8px; padding: 12px 16px; font-weight: 800; cursor: pointer; }
  .primary-button { margin-top: 8px; color: #07101e; background: #9bc0ff; }
  .primary-button:disabled, .quiet-button:disabled { opacity: .55; cursor: not-allowed; }
  .quiet-button { color: #dce6f6; border: 1px solid rgba(169,190,222,.18); background: rgba(255,255,255,.04); }
  .security-note { margin: 20px 0 0; color: #75839a; font-size: 12px; line-height: 1.6; }
  .page-heading { display: flex; justify-content: space-between; align-items: end; gap: 20px; }
  .status-summary { display: grid; grid-template-columns: repeat(3, 1fr); gap: 12px; margin: 30px 0 0; }\n  .status-summary article { display: flex; justify-content: space-between; align-items: center; padding: 16px 18px; border: 1px solid rgba(169,190,222,.12); border-radius: 10px; background: rgba(16,24,39,.62); }\n  .status-summary span { color: #91a0b8; font-size: 12px; }\n  .status-summary strong { font: 800 22px Manrope, Arial, sans-serif; }\n  .toolbar { display: flex; align-items: center; gap: 12px; margin: 16px 0 20px; padding: 14px; border: 1px solid rgba(169,190,222,.12); border-radius: 12px; background: rgba(16,24,39,.6); }
  .toolbar select { width: auto; min-width: 145px; }\n  .toolbar .search-input { flex: 1; min-width: 170px; }\n  .toolbar .search-label { white-space: nowrap; }\n  .export-button { white-space: nowrap; }
  .count { margin-left: auto; color: #91a0b8; font-size: 13px; }
  .enquiry-list { display: grid; gap: 14px; }
  .enquiry-card { padding: 24px; border: 1px solid rgba(169,190,222,.14); border-radius: 14px; background: rgba(16,24,39,.82); }
  .card-top, .card-footer { display: flex; justify-content: space-between; align-items: start; gap: 20px; }
  .enquiry-id { color: #8292ab; font-size: 11px; font-weight: 800; letter-spacing: .12em; }
  .enquiry-card h2 { margin: 7px 0 5px; font: 700 20px/1.3 Manrope, Arial, sans-serif; }
  .client { margin: 0; color: #aebbd0; font-size: 13px; }
  .client span { color: #64748b; padding: 0 4px; }
  .status-pill { flex: 0 0 auto; padding: 7px 10px; border-radius: 999px; font-size: 11px; font-weight: 800; text-transform: capitalize; }
  .status-new { color: #a5d0ff; background: rgba(59,130,246,.15); }
  .status-progress { color: #fcd58b; background: rgba(245,158,11,.13); }
  .status-closed { color: #7ce3c5; background: rgba(16,185,129,.13); }
  .message { margin: 22px 0; color: #d0d9e8; line-height: 1.75; white-space: pre-wrap; overflow-wrap: anywhere; }
  .card-footer { align-items: end; padding-top: 17px; border-top: 1px solid rgba(169,190,222,.1); }
  .contact-meta { display: grid; gap: 7px; color: #8292ab; font-size: 12px; }
  .contact-meta a { color: #9bc0ff; text-decoration: none; }
  .status-control { display: grid; gap: 6px; min-width: 150px; }
  .status-control select { padding: 9px 10px; font-size: 12px; }
  .heading-actions { display:flex; gap:10px; flex-wrap:wrap; }
  .client-list { display:grid; gap:14px; }
  .client-card { display:flex; align-items:center; justify-content:space-between; gap:16px; padding:20px; border:1px solid var(--line); border-radius:16px; background:var(--surface); }
  .client-card h2 { margin:0 0 5px; font-size:1.05rem; }
  .client-card p { margin:0 0 5px; color:var(--muted); }
  .client-card a { color:var(--accent); }
  .client-card > span, .converted-label { color:var(--muted); font-size:.85rem; }
  .notes-toggle-row { margin-top: 16px; padding-top: 13px; border-top: 1px solid rgba(169,190,222,.1); }
  .notes-toggle { padding: 0; border: 0; background: transparent; color: #9bc0ff; font: 700 12px 'DM Sans', Arial, sans-serif; cursor: pointer; }
  .notes-toggle span { color: #7f91aa; margin-left: 6px; }
  .notes-panel { margin-top: 15px; padding: 18px; border-radius: 10px; background: rgba(5,12,23,.55); border: 1px solid rgba(169,190,222,.1); }
  .note-form { display: grid; gap: 9px; margin: 0; }
  .note-form textarea { width: 100%; resize: vertical; border: 1px solid rgba(169,190,222,.2); border-radius: 8px; padding: 11px 12px; color: #eef3fb; background: #0b1321; font: inherit; line-height: 1.6; }
  .note-form-footer { display: flex; justify-content: space-between; align-items: center; color: #75839a; font-size: 11px; }
  .note-form-footer .primary-button { margin: 0; padding: 9px 13px; }
  .note-list { display: grid; gap: 9px; margin-top: 14px; }
  .note-item { padding: 12px; border-radius: 8px; background: rgba(255,255,255,.035); }
  .note-item p { margin: 0; color: #cbd5e1; font-size: 13px; line-height: 1.6; white-space: pre-wrap; overflow-wrap: anywhere; }
  .note-item time, .notes-empty { display: block; margin-top: 8px; color: #8292ab; font-size: 11px; }
  .reminder-section { margin-top: 20px; padding-top: 18px; border-top: 1px solid rgba(169,190,222,.12); }
  .reminder-heading { display: flex; justify-content: space-between; gap: 12px; align-items: baseline; margin-bottom: 12px; }
  .reminder-heading strong { color: #e7edf8; font-size: 13px; }
  .reminder-heading span { color: #8292ab; font-size: 11px; }
  .reminder-form { display: grid; grid-template-columns: 1fr 1fr auto; gap: 8px; align-items: end; margin: 0; }
  .reminder-form label { display: grid; gap: 6px; color: #9aa9bf; font-size: 11px; }
  .reminder-form input { min-width: 0; width: 100%; padding: 10px; border: 1px solid rgba(169,190,222,.2); border-radius: 8px; color: #eef3fb; background: #0b1321; font: inherit; font-size: 12px; }
  .reminder-form button { align-self: end; margin: 0; padding: 10px 12px; white-space: nowrap; }
  .reminder-list { display: grid; gap: 8px; margin-top: 12px; }
  .reminder-item { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 11px 12px; border-radius: 8px; background: rgba(255,255,255,.035); border-left: 2px solid #6e94c8; }
  .reminder-item.overdue { border-left-color: #ef8b82; }
  .reminder-item.completed { opacity: .58; border-left-color: #70b99b; }
  .reminder-item strong { display: block; color: #dce5f2; font-size: 12px; }
  .reminder-item time { display: block; margin-top: 4px; color: #8292ab; font-size: 10px; }
  .reminder-complete { border: 1px solid rgba(169,190,222,.2); border-radius: 7px; padding: 7px 9px; color: #bcd1ef; background: transparent; font-size: 10px; cursor: pointer; }
  @media (max-width: 620px) { .reminder-form { grid-template-columns: 1fr; } }
  .empty-state { margin-top: 24px; padding: 64px 20px; text-align: center; border: 1px dashed rgba(169,190,222,.2); border-radius: 14px; color: #91a0b8; }
  .empty-state h2 { margin: 12px 0 6px; color: #e8edf6; font: 700 20px Manrope, Arial, sans-serif; }
  .empty-state p { margin: 0; font-size: 13px; }
  .empty-icon { color: #5eead4; font-size: 28px; }
  .feedback { padding: 12px 14px; border-radius: 8px; font-size: 13px; line-height: 1.5; }
  .error { color: #fecaca; background: rgba(185,28,28,.15); }
  .success { color: #a7f3d0; background: rgba(5,150,105,.14); }
  @media (max-width: 620px) {
    .admin-header { height: 72px; padding: 0 20px; }
    .admin-main { padding-top: 42px; }
    .login-panel { margin: 4vh auto; padding: 26px 22px; }
    .page-heading { align-items: start; flex-direction: column; }
    .status-summary { gap: 7px; }
    .status-summary article { padding: 12px; align-items: flex-start; flex-direction: column; gap: 5px; }
    .toolbar { flex-wrap: wrap; }
    .toolbar .search-input { flex-basis: 100%; order: 2; }
    .toolbar select { flex: 1; }
    .count { margin-left: auto; }
    .export-button { width: 100%; }
    .card-top, .card-footer { flex-direction: column; align-items: stretch; }
    .status-pill { align-self: start; }
  }
</style>
