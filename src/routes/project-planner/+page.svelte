<script lang="ts">
  import { onMount } from 'svelte';
  import { createElement } from 'react';
  import { createRoot, type Root } from 'react-dom/client';
  import ProjectPlanner from '$lib/ProjectPlanner';

  let host: HTMLDivElement;
  let root: Root | undefined;

  onMount(() => {
    if (!host) return;
    root = createRoot(host);
    root.render(createElement(ProjectPlanner));
    return () => {
      root?.unmount();
      root = undefined;
    };
  });
</script>

<svelte:head>
  <title>Plan a Project | Nabibia Systems</title>
  <meta name="description" content="Plan your next website, application, backend system or digital product with Nabibia Systems. Share your goals, budget and timeline to start a focused discovery conversation." />
</svelte:head>

<div class="planner-page">
  <header>
    <a class="brand" href="/"><span class="mark">N<span>.</span></span><span>NABIBIA<small>SYSTEMS</small></span></a>
    <nav><a href="/#services">Services</a><a href="/#products">Our work</a><a href="/technology">Technology</a><a class="contact" href="/#contact">Contact us ↗</a></nav>
  </header>
  <main>
    <a class="back-link" href="/">← Back to Nabibia Systems</a>
    <div class="intro"><p class="eyebrow">LET'S MAKE A PLAN</p><h1>Start with a clearer brief.</h1><p>Good projects begin with a shared understanding of the problem. Organise your goals, budget and timeline, then send your brief directly to our team.</p></div>
    <div class="planner-card"><div bind:this={host}></div></div>
    <p class="page-note">Nabibia Systems · Engineering what's next.</p>
  </main>
</div>

<style>
  :global(body){margin:0;background:#080d18;color:#eef3fb;font-family:'DM Sans',Arial,sans-serif}:global(*){box-sizing:border-box}.planner-page{min-height:100vh;background:radial-gradient(ellipse at 80% 0%,rgba(45,83,139,.18),transparent 35%),#080d18}.planner-page header{height:78px;width:min(1120px,calc(100% - 44px));margin:auto;display:flex;align-items:center;justify-content:space-between;border-bottom:1px solid rgba(169,190,222,.13)}.brand{display:flex;align-items:center;gap:11px;color:#f5f7fc;text-decoration:none;font:800 13px Manrope;letter-spacing:.14em}.mark{font-size:28px;letter-spacing:-.1em}.mark span{color:#5eead4}.brand small{display:block;color:#8493a9;font-size:9px;letter-spacing:.3em;margin-top:4px}nav{display:flex;align-items:center;gap:25px}nav a{color:#aab8cc;text-decoration:none;font-size:12px}.contact{padding:10px 14px;border:1px solid rgba(169,190,222,.2);border-radius:7px;color:white}.planner-page main{width:min(900px,calc(100% - 44px));margin:auto;padding:35px 0 55px}.back-link{color:#9bc0ff;text-decoration:none;font-size:12px}.intro{padding:50px 0 25px}.eyebrow{color:#5eead4;font-size:10px;font-weight:800;letter-spacing:.2em}.intro h1{font:800 clamp(36px,6vw,62px)/1.05 Manrope;letter-spacing:-.06em;margin:14px 0}.intro>p:last-child{max-width:650px;color:#9aa9bf;line-height:1.8;font-size:14px}.planner-card{padding:clamp(22px,4vw,42px);border:1px solid rgba(169,190,222,.14);border-radius:14px;background:rgba(16,24,39,.82)}.page-note{padding-top:26px;color:#6e7d93;font-size:10px}@media(max-width:600px){nav a:not(.contact){display:none}.planner-page header{height:68px}.intro{padding-top:38px}}
</style>
