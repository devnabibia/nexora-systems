<script lang="ts">
  import { page } from '$app/state';

  let { data } = $props();
  const project = $derived(data.project);
</script>

<svelte:head>
  <title>{project ? `${project.name} — Nexora Systems` : 'Project not found — Nexora Systems'}</title>
  <meta name="description" content={project?.summary ?? 'Explore selected work from Nexora Systems.'} />
</svelte:head>

<main class="case-page">
  <header class="case-nav">
    <a class="brand" href="/"><span class="brand-symbol">N<span>.</span></span><span class="brand-name">NEXORA <small>SYSTEMS</small></span></a>
    <a class="back-link" href="/#products">← All projects</a>
  </header>

  {#if project}
    <section class="case-hero">
      <p class="eyebrow">Selected work / {project.category}</p>
      <div class="hero-layout">
        <div>
          <h1>{project.name}<span>.</span></h1>
          <p class="summary">{project.summary}</p>
          <a class="primary-link" href={project.github} target="_blank" rel="noreferrer">Explore source on GitHub <span>↗</span></a>
        </div>
        <div class="project-symbol" aria-hidden="true">{project.mark}<span></span></div>
      </div>
    </section>

    <section class="case-content">
      <article class="overview">
        <p class="eyebrow">Overview</p>
        <h2>Built around a practical problem.</h2>
        <p>{project.overview}</p>
      </article>
      <article class="focus">
        <p class="eyebrow">Product focus</p>
        <h2>What it explores</h2>
        <ul>
          {#each project.focus as item, index}
            <li><span>{String(index + 1).padStart(2, '0')}</span>{item}</li>
          {/each}
        </ul>
      </article>
    </section>

    <section class="case-footer">
      <div><p class="eyebrow">Have a similar challenge?</p><h2>Let's build something useful.</h2></div>
      <a class="primary-link" href="/#contact">Start a conversation <span>↗</span></a>
    </section>
  {:else}
    <section class="not-found">
      <p class="eyebrow">404 / Project unavailable</p>
      <h1>We couldn't find that project.</h1>
      <p>The project may have moved or the link may be incorrect.</p>
      <a class="primary-link" href="/#products">Browse all projects <span>↗</span></a>
    </section>
  {/if}
</main>

<style>
  .case-page{min-height:100vh;background:#080d18;color:#f4f6fb;padding:0 max(24px,calc((100vw - 1120px)/2))}
  .case-nav{height:82px;display:flex;align-items:center;justify-content:space-between;border-bottom:1px solid rgba(169,190,222,.14)}
  .brand{display:inline-flex;align-items:center;gap:11px}.brand-symbol{width:37px;height:37px;border:1px solid rgba(118,169,255,.5);border-radius:10px;display:grid;place-items:center;font:800 1.2rem Manrope;color:#eaf2ff;background:linear-gradient(145deg,rgba(118,169,255,.2),rgba(94,234,212,.06))}.brand-symbol span,.brand-name small{color:#5eead4}.brand-name{font:800 .92rem Manrope;letter-spacing:.12em}.brand-name small{display:block;font:600 .56rem 'DM Sans';letter-spacing:.34em;margin-top:3px}
  .back-link{font-size:.82rem;color:#a9caff}.case-hero{padding:105px 0 95px;border-bottom:1px solid rgba(169,190,222,.14)}.eyebrow{color:#5eead4;text-transform:uppercase;letter-spacing:.18em;font-size:.7rem;font-weight:700}.hero-layout{display:flex;justify-content:space-between;align-items:center;gap:35px}.case-hero h1,.not-found h1{font:800 clamp(3.4rem,9vw,7rem)/1 Manrope;letter-spacing:-.07em;margin:22px 0}.case-hero h1 span{color:#5eead4}.summary{font-size:1.2rem;line-height:1.7;color:#a5b2c6;max-width:650px}.primary-link{display:inline-flex;gap:12px;align-items:center;margin-top:25px;padding:13px 18px;border-radius:8px;background:#9bc0ff;color:#07101e;font-weight:700;font-size:.85rem}.primary-link span{color:#087d7a}.project-symbol{width:210px;height:210px;flex:0 0 210px;display:grid;place-items:center;position:relative;border:1px solid rgba(139,183,255,.35);border-radius:48px;background:radial-gradient(circle,rgba(83,143,231,.3),transparent 65%),#101d31;font:800 6rem Manrope;color:#eaf2ff;box-shadow:0 0 80px rgba(73,139,225,.12)}.project-symbol span{position:absolute;inset:22px;border:1px solid rgba(185,211,255,.2);border-radius:38%;transform:rotate(35deg)}.case-content{display:grid;grid-template-columns:1fr 1fr;gap:90px;padding:85px 0}.case-content h2,.case-footer h2{font:700 clamp(1.8rem,4vw,2.8rem)/1.15 Manrope;letter-spacing:-.045em;margin:15px 0 20px}.overview>p:last-child{color:#a5b2c6;line-height:1.9;max-width:520px}.focus ul{list-style:none;padding:0;margin:25px 0 0;border-top:1px solid rgba(169,190,222,.14)}.focus li{display:flex;align-items:center;gap:17px;padding:17px 0;border-bottom:1px solid rgba(169,190,222,.14);color:#c4d0e2;font-size:.9rem}.focus li span{color:#5eead4;font-size:.72rem}.case-footer{padding:45px 0 80px;border-top:1px solid rgba(169,190,222,.14);display:flex;justify-content:space-between;align-items:center;gap:25px}.case-footer .primary-link{margin:0}.not-found{padding:140px 0}.not-found>p:not(.eyebrow){color:#a5b2c6}.not-found h1{font-size:clamp(2.8rem,7vw,5rem);max-width:700px}
  @media(max-width:700px){.case-page{padding:0 20px}.case-hero{padding:75px 0}.hero-layout{align-items:flex-start;flex-direction:column-reverse}.project-symbol{width:130px;height:130px;flex-basis:130px;border-radius:30px;font-size:4rem}.case-content{grid-template-columns:1fr;gap:50px;padding:65px 0}.case-footer{align-items:flex-start;flex-direction:column}.case-footer .primary-link{margin-top:5px}}
</style>
