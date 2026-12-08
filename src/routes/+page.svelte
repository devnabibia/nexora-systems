<script lang="ts">
  import { onMount } from 'svelte';

  let menuOpen = $state(false);
  let enquiry = $state({ name: '', email: '', company: '', subject: '', message: '' });
  let submitting = $state(false);
  let enquiryMessage = $state('');
  let enquiryError = $state(false);

  async function submitEnquiry(event: SubmitEvent) {
    event.preventDefault();
    if (submitting) return;
    submitting = true;
    enquiryMessage = '';
    enquiryError = false;
    try {
      const response = await fetch(`${API_BASE_URL}/api/v1/contact`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(enquiry)
      });
      const result = await response.json();
      if (!response.ok) throw new Error(result.error ?? 'We could not send your enquiry. Please try again.');
      enquiryMessage = result.message ?? 'Thank you. Your enquiry has been sent.';
      enquiry = { name: '', email: '', company: '', subject: '', message: '' };
    } catch (error) {
      enquiryError = true;
      enquiryMessage = error instanceof Error ? error.message : 'Something went wrong. Please email us directly.';
    } finally {
      submitting = false;
    }
  }
  const API_BASE_URL = 'https://nexora-api-7p2e.onrender.com';

  let services = $state([
    { number: '01', title: 'Custom software', text: 'Purpose-built web applications and platforms shaped around the way your business works.', icon: '⌘' },
    { number: '02', title: 'Digital products', text: 'From first prototype to production, we turn useful ideas into dependable digital experiences.', icon: '◇' },
    { number: '03', title: 'Cloud & infrastructure', text: 'Secure deployments, resilient systems, integrations and infrastructure that can grow with you.', icon: '⌁' },
    { number: '04', title: 'Technical consulting', text: 'Practical engineering guidance, architecture reviews and support for your next stage of growth.', icon: '↗' }
  ]);

  let products = $state([
    { name: 'TouchIn', type: 'Inventory management', description: 'A multi-branch inventory and sales platform designed to give teams a clearer view of stock and operations.', tag: 'Business operations', mark: 'T', url: 'https://github.com/devnabibia/TouchIn' },
    { name: 'WSChat', type: 'Communication platform', description: 'A modern messaging experience with real-time conversations and voice and video communication.', tag: 'Communication', mark: 'W', url: 'https://github.com/devnabibia/wschat' },
    { name: 'Fursa', type: 'Opportunity marketplace', description: 'A platform connecting people to work opportunities and helping businesses find the talent they need.', tag: 'Marketplace', mark: 'F', url: 'https://github.com/devnabibia/Fursa' },
    { name: 'Finance Tracker', type: 'Personal finance', description: 'A straightforward way to organise income, expenses and understand everyday financial activity.', tag: 'Financial tools', mark: '₣', url: 'https://github.com/devnabibia/finance_tracker' }
  ]);

  const repositories = [
    { name: 'Dennis-nangendo-', description: 'An engineering and development workspace.', url: 'https://github.com/devnabibia/Dennis-nangendo-' },
    { name: 'hmis', description: 'Repository for a hospital management information system.', url: 'https://github.com/devnabibia/hmis' },
    { name: 'hospital-management-system', description: 'A project repository focused on hospital management workflows.', url: 'https://github.com/devnabibia/hospital-management-system' },
    { name: 'banking', description: 'A bank management system built with PHP, MySQL, HTML, CSS and Bootstrap.', url: 'https://github.com/devnabibia/banking' },
    { name: 'Devnabibia-', description: 'A development repository from the Devnabibia workspace.', url: 'https://github.com/devnabibia/Devnabibia-' },
    { name: 'vcard-personal-portfolio-master', description: 'A personal portfolio and vCard website project.', url: 'https://github.com/devnabibia/vcard-personal-portfolio-master' },
    { name: 'alx-student', description: 'A repository associated with ALX software engineering studies.', url: 'https://github.com/devnabibia/alx-student' },
    { name: 'personal_website', description: 'A personal website project.', url: 'https://github.com/devnabibia/personal_website' },
    { name: 'alx-zero_day', description: 'An introductory ALX repository covering early software engineering exercises.', url: 'https://github.com/devnabibia/alx-zero_day' },
    { name: 'alx_jael', description: 'A repository from the ALX learning and development workspace.', url: 'https://github.com/devnabibia/alx_jael' }
  ];

  const year = new Date().getFullYear();

  onMount(() => {
    let active = true;

    async function loadCompanyData() {
      try {
        const [servicesResponse, projectsResponse] = await Promise.all([
          fetch(`${API_BASE_URL}/api/v1/services`),
          fetch(`${API_BASE_URL}/api/v1/projects`)
        ]);

        if (!servicesResponse.ok || !projectsResponse.ok) {
          throw new Error('The Nexora API returned an unsuccessful response.');
        }

        const [servicesPayload, projectsPayload] = await Promise.all([
          servicesResponse.json(),
          projectsResponse.json()
        ]);

        if (!active) return;

        if (Array.isArray(servicesPayload.data)) {
          services = servicesPayload.data.map((item: { name: string; description: string }, index: number) => ({
            number: String(index + 1).padStart(2, '0'),
            title: item.name,
            text: item.description,
            icon: ['⌘', '◇', '⌁', '↗'][index % 4]
          }));
        }

        if (Array.isArray(projectsPayload.data)) {
          const presentation: Record<string, { type: string; tag: string; mark: string }> = {
            touchin: { type: 'Inventory management', tag: 'Business operations', mark: 'T' },
            wschat: { type: 'Communication platform', tag: 'Communication', mark: 'W' },
            fursa: { type: 'Opportunity marketplace', tag: 'Marketplace', mark: 'F' },
            'finance-tracker': { type: 'Personal finance', tag: 'Financial tools', mark: '₣' }
          };

          products = projectsPayload.data.map((item: { slug: string; name: string; description: string; url: string }) => ({
            name: item.name,
            type: presentation[item.slug]?.type ?? 'Software product',
            description: item.description,
            tag: presentation[item.slug]?.tag ?? 'Nexora project',
            mark: presentation[item.slug]?.mark ?? item.name.charAt(0).toUpperCase(),
            url: item.url
          }));
        }
      } catch (error) {
        console.warn('Using the built-in Nexora content because the API is not available:', error);
      }
    }

    void loadCompanyData();
    return () => {
      active = false;
    };
  });
</script>

<svelte:head>
  <title>Nexora Systems — Engineering What's Next</title>
  <meta name="description" content="Nexora Systems designs and builds thoughtful software, digital products and reliable technology for businesses ready to move forward." />
  <meta name="keywords" content="Nexora Systems, software development, custom software, cloud solutions, digital products, Kenya" />
  <meta property="og:title" content="Nexora Systems — Engineering What's Next" />
  <meta property="og:description" content="Thoughtful software. Reliable systems. Meaningful progress." />
  <meta property="og:type" content="website" />
</svelte:head>

<header class="topbar">
  <div class="container nav-wrap">
    <a class="brand" href="#home" aria-label="Nexora Systems home">
      <span class="brand-symbol">N<span>.</span></span>
      <span class="brand-name">NEXORA <small>SYSTEMS</small></span>
    </a>
    <button class="menu-toggle" aria-label="Toggle navigation" aria-expanded={menuOpen} onclick={() => menuOpen = !menuOpen}>☰</button>
    <nav class:open={menuOpen} aria-label="Main navigation">
      <a href="#services" onclick={() => menuOpen = false}>What we do</a>
      <a href="#products" onclick={() => menuOpen = false}>Our work</a>
      <a href="#about" onclick={() => menuOpen = false}>About</a>
      <a href="/technology" onclick={() => menuOpen = false}>Technology</a>
      <a href="/project-planner" onclick={() => menuOpen = false}>Plan a project</a>
      <a class="nav-contact" href="#contact" onclick={() => menuOpen = false}>Let's talk <span>↗</span></a>
    </nav>
  </div>
</header>

<main>
  <section class="hero" id="home">
    <div class="hero-glow glow-one"></div><div class="hero-glow glow-two"></div>
    <div class="container hero-grid">
      <div class="hero-copy">
        <div class="status"><span></span> INDEPENDENT SOFTWARE & TECHNOLOGY COMPANY</div>
        <p class="eyebrow">Engineering what's next.</p>
        <h1>We build technology that moves <em>business forward.</em></h1>
        <p class="hero-description">Thoughtful software. Reliable systems. Meaningful progress. We partner with ambitious teams to turn complex challenges into useful digital solutions.</p>
        <div class="hero-actions">
          <a class="btn btn-primary" href="#contact">Start a conversation <span>↗</span></a>
          <a class="btn btn-outline" href="#products">Explore our work <span>↓</span></a>
        </div>
        <div class="hero-note"><span class="note-line"></span><span>Built with purpose. Designed for what comes next.</span></div>
      </div>
      <div class="hero-art" aria-label="Abstract illustration representing connected technology systems">
        <div class="orbit orbit-a"></div><div class="orbit orbit-b"></div><div class="orbit orbit-c"></div>
        <div class="core"><div class="core-inner">N<span>.</span></div></div>
        <div class="node node-top"><span class="node-dot"></span><small>IDEAS</small></div>
        <div class="node node-right"><span class="node-dot"></span><small>ENGINEERING</small></div>
        <div class="node node-bottom"><span class="node-dot"></span><small>IMPACT</small></div>
        <div class="node node-left"><span class="node-dot"></span><small>PEOPLE</small></div>
        <div class="art-caption"><span>01 / 04</span><span>CONNECTED BY DESIGN</span></div>
      </div>
    </div>
    <div class="container hero-bottom"><span>SOFTWARE DEVELOPMENT</span><i></i><span>DIGITAL PRODUCTS</span><i></i><span>CLOUD & SYSTEMS</span><i></i><span>TECHNOLOGY CONSULTING</span></div>
  </section>

  <section class="section services" id="services">
    <div class="container">
      <div class="section-heading">
        <p class="eyebrow">What we do</p>
        <h2>Technology should solve real problems.</h2>
        <p>We bring product thinking and engineering discipline together to create solutions that are useful today and ready for tomorrow.</p>
      </div>
      <div class="service-grid">
        {#each services as service}
          <article class="service-card">
            <div class="service-top"><span class="service-icon">{service.icon}</span><span class="service-number">{service.number}</span></div>
            <h3>{service.title}</h3><p>{service.text}</p><a href="#contact" aria-label="Discuss {service.title}">Discuss a project <span>↗</span></a>
          </article>
        {/each}
      </div>
    </div>
  </section>

  <section class="section products" id="products">
    <div class="container">
      <div class="section-heading">
        <p class="eyebrow">Selected work & products</p>
        <h2>Ideas made useful.</h2>
        <p>We explore and build digital products across business operations, communication, finance and marketplaces.</p>
      </div>
      <div class="product-grid">
        {#each products as product, i}
          <article class="product-card">
            <div class="product-visual visual-{i + 1}"><span class="product-mark">{product.mark}</span><span class="visual-orbit"></span><span class="visual-caption">{product.tag}</span></div>
            <div class="product-info"><p class="product-type">{product.type}</p><h3>{product.name}</h3><p>{product.description}</p><a href={product.url ?? '#contact'} target={product.url ? '_blank' : undefined} rel={product.url ? 'noreferrer' : undefined}>Learn more <span>↗</span></a></div>
          </article>
        {/each}
      </div>
      <div class="repo-heading">
        <p class="eyebrow">More from GitHub</p>
        <h3>Explore our repositories.</h3>
        <p>Browse the first ten repositories from our GitHub project list.</p>
      </div>
      <div class="repo-grid">
        {#each repositories as repository, i}
          <article class="repo-card">
            <div class="repo-card-top"><span class="repo-index">{String(i + 1).padStart(2, '0')}</span><span class="repo-mark">↗</span></div>
            <h3>{repository.name}</h3>
            <p>{repository.description}</p>
            <a href={repository.url} target="_blank" rel="noreferrer">View repository <span>↗</span></a>
          </article>
        {/each}
      </div>
      <p class="product-footnote">A selection of products in our growing portfolio. Product availability and features may vary.</p>
    </div>
  </section>

  <section class="statement" id="about">
    <div class="container statement-grid">
      <div><p class="eyebrow">Why Nexora</p><h2>Good technology is more than code. <em>It's progress you can feel.</em></h2></div>
      <div class="statement-copy"><p>At Nexora Systems, we believe the best digital solutions start with understanding people and the problems they face. We approach every challenge with curiosity, clear thinking and a commitment to building things that last.</p><p>From focused tools to connected platforms, our goal is simple: make technology work better for the people who depend on it.</p><a class="text-link" href="#contact">Tell us what you're working on <span>↗</span></a></div>
    </div>
  </section>

  <section class="section approach">
    <div class="container approach-grid">
      <div class="section-heading"><p class="eyebrow">How we work</p><h2>Clear thinking. Careful execution.</h2><p>We keep collaboration practical and transparent, from the first conversation through delivery and beyond.</p></div>
      <div class="steps">
        <div class="step"><span>01</span><div><h3>Understand</h3><p>We listen, ask better questions and get clear on the outcome that matters.</p></div></div>
        <div class="step"><span>02</span><div><h3>Design & build</h3><p>We shape a considered solution and develop it in focused, testable steps.</p></div></div>
        <div class="step"><span>03</span><div><h3>Deliver & improve</h3><p>We launch with care, learn from real use and keep making the product better.</p></div></div>
      </div>
    </div>
  </section>


  <section class="section technology" id="technology">
    <div class="container technology-grid">
      <div class="section-heading">
        <p class="eyebrow">Our technology</p>
        <h2>Modern tools. Thoughtful engineering.</h2>
        <p>We work across frontend, backend and cloud engineering, selecting a stack that fits the product and the people who depend on it.</p>
        <a class="text-link" href="/technology">Explore our technology stack <span>↗</span></a>
      </div>
      <div class="technology-tags">
        <span>React</span><span>TypeScript</span><span>SvelteKit</span><span>Go</span><span>Node.js</span><span>Python</span><span>PostgreSQL</span><span>Docker</span><span>AWS & Cloud</span>
      </div>
    </div>
  </section>

  <section class="contact-section" id="contact">
    <div class="container contact-panel">
      <div class="contact-intro"><p class="eyebrow">Have a challenge in mind?</p><h2>Let's build something <em>that matters.</em></h2><p>Tell us about the idea, the problem or the opportunity. We'll get back to you as soon as possible.</p><a class="contact-email" href="mailto:nangendodennis@gmail.com">Prefer email? nangendodennis@gmail.com</a></div>
      <form class="enquiry-form" onsubmit={submitEnquiry}>
        <div class="form-row">
          <label>Your name<input required minlength="2" maxlength="100" autocomplete="name" bind:value={enquiry.name} placeholder="Jane Doe" /></label>
          <label>Email address<input required type="email" maxlength="254" autocomplete="email" bind:value={enquiry.email} placeholder="jane@company.com" /></label>
        </div>
        <label>Company <span class="optional">(optional)</span><input maxlength="120" autocomplete="organization" bind:value={enquiry.company} placeholder="Your organisation" /></label>
        <label>What can we help with?<input required minlength="3" maxlength="120" bind:value={enquiry.subject} placeholder="Website, platform, API, consulting..." /></label>
        <label>Tell us a little more<textarea required minlength="20" maxlength="5000" rows="5" bind:value={enquiry.message} placeholder="Share the challenge, goals and any useful context..." /></label>
        {#if enquiryMessage}<p class:form-error={enquiryError} class="form-feedback" role="status">{enquiryMessage}</p>{/if}
        <button class="btn btn-primary submit-button" type="submit" disabled={submitting}>{submitting ? 'Sending enquiry…' : 'Send enquiry'} <span>↗</span></button>
        <p class="form-privacy">Your details are used only to respond to this enquiry.</p>
      </form>
    </div>
  </section>
</main>

<footer>
  <div class="container footer-main">
    <a class="brand" href="#home"><span class="brand-symbol">N<span>.</span></span><span class="brand-name">NEXORA <small>SYSTEMS</small></span></a>
    <p>Engineering what's next.</p>
    <div class="footer-links"><a href="https://github.com/devnabibia" target="_blank" rel="noreferrer">GitHub ↗</a><a href="https://medium.com/@devnabibia" target="_blank" rel="noreferrer">Insights ↗</a><a href="mailto:nangendodennis@gmail.com">Email ↗</a></div>
  </div>
  <div class="container footer-bottom"><span>© {year} Nexora Systems. All rights reserved.</span><span>Thoughtfully engineered.</span></div>
</footer>

<style>
  .topbar{position:sticky;top:0;z-index:20;background:rgba(8,13,24,.84);backdrop-filter:blur(18px);border-bottom:1px solid var(--line)}
  .nav-wrap{height:78px;display:flex;align-items:center;justify-content:space-between}
  .brand{display:inline-flex;align-items:center;gap:11px}.brand-symbol{width:37px;height:37px;border:1px solid rgba(118,169,255,.5);border-radius:10px;display:grid;place-items:center;font:800 1.2rem Manrope;color:#eaf2ff;background:linear-gradient(145deg,rgba(118,169,255,.2),rgba(94,234,212,.06))}.brand-symbol span,.brand-name small{color:var(--cyan)}.brand-name{font:800 .92rem Manrope;letter-spacing:.12em}.brand-name small{display:block;font:600 .56rem 'DM Sans';letter-spacing:.34em;margin-top:3px}
  nav{display:flex;align-items:center;gap:36px}nav>a{font-size:.84rem;color:#aebbd0;transition:color .2s}nav>a:hover{color:white}.nav-contact{padding:10px 15px;border:1px solid var(--line);border-radius:7px;color:white}.nav-contact span,.hero-actions span{color:var(--cyan);margin-left:7px}.menu-toggle{display:none;background:none;color:white;border:0;font-size:1.4rem}
  .hero{position:relative;overflow:hidden;padding:105px 0 25px;background:radial-gradient(ellipse at 70% 45%,rgba(27,63,111,.18),transparent 42%),linear-gradient(180deg,#0a1120,#080d18)}
  .hero-grid{display:grid;grid-template-columns:1.05fr .95fr;align-items:center;gap:40px;min-height:510px}.hero-copy{position:relative;z-index:2}.status{display:inline-flex;align-items:center;gap:9px;color:#aab8cc;font-size:.65rem;letter-spacing:.13em;border:1px solid var(--line);border-radius:30px;padding:9px 12px;margin-bottom:35px}.status span{width:7px;height:7px;border-radius:50%;background:var(--cyan);box-shadow:0 0 12px var(--cyan)}
  .hero-copy h1{font:800 clamp(3rem,6vw,5.2rem)/1.04 Manrope,sans-serif;letter-spacing:-.065em;margin:17px 0 23px;max-width:690px}.hero-copy h1 em,.statement h2 em,.contact-panel h2 em{font-style:normal;color:#8bb7ff}.hero-description{max-width:560px;color:#a5b2c6;font-size:1.03rem;line-height:1.85}.hero-actions{display:flex;gap:12px;flex-wrap:wrap;margin-top:32px}.hero-note{display:flex;align-items:center;gap:12px;color:#77869d;font-size:.75rem;margin-top:54px}.note-line{width:34px;height:1px;background:var(--cyan)}
  .hero-art{position:relative;aspect-ratio:1/1;max-width:510px;width:100%;justify-self:end;display:grid;place-items:center}.orbit{position:absolute;border:1px solid rgba(129,169,228,.18);border-radius:50%;transform:rotate(-22deg)}.orbit-a{width:94%;height:57%}.orbit-b{width:77%;height:77%;transform:rotate(42deg);border-style:dashed}.orbit-c{width:58%;height:94%;transform:rotate(65deg);border-color:rgba(94,234,212,.17)}.core{width:145px;height:145px;border-radius:38px;display:grid;place-items:center;background:linear-gradient(145deg,#1c3a63,#101b30);border:1px solid rgba(139,183,255,.5);box-shadow:0 0 80px rgba(73,139,225,.24),inset 0 0 35px rgba(118,169,255,.12);transform:rotate(-8deg)}.core-inner{font:800 4.2rem Manrope;color:#eaf2ff;transform:rotate(8deg);letter-spacing:-.1em}.core-inner span{color:var(--cyan)}.node{position:absolute;display:flex;align-items:center;gap:8px;padding:9px 12px;border:1px solid rgba(158,184,222,.2);background:rgba(13,23,40,.88);border-radius:7px;color:#b7c5da;font-size:.6rem;letter-spacing:.13em}.node-dot{width:6px;height:6px;border-radius:50%;background:var(--cyan);box-shadow:0 0 10px var(--cyan)}.node-top{top:8%;left:42%}.node-right{right:-1%;top:48%}.node-bottom{bottom:9%;left:41%}.node-left{left:-2%;top:49%}.art-caption{position:absolute;bottom:0;left:4%;right:4%;display:flex;justify-content:space-between;color:#66758d;font-size:.58rem;letter-spacing:.16em}.hero-bottom{border-top:1px solid var(--line);margin-top:65px;padding-top:23px;display:flex;justify-content:space-between;gap:15px;color:#76859b;font-size:.62rem;letter-spacing:.14em}.hero-bottom i{width:4px;height:4px;border-radius:50%;background:var(--cyan);align-self:center}
  .hero-glow{position:absolute;border-radius:50%;filter:blur(90px);pointer-events:none}.glow-one{width:240px;height:240px;background:rgba(40,100,190,.12);right:12%;top:20%}.glow-two{width:180px;height:180px;background:rgba(25,160,151,.07);left:25%;bottom:0}
  .services{background:#0b1220}.service-grid{display:grid;grid-template-columns:repeat(4,1fr);border:1px solid var(--line);border-radius:12px;overflow:hidden}.service-card{padding:27px 24px 25px;min-height:275px;border-right:1px solid var(--line);background:linear-gradient(145deg,rgba(255,255,255,.025),transparent);transition:background .2s}.service-card:last-child{border:0}.service-card:hover{background:rgba(118,169,255,.07)}.service-top{display:flex;justify-content:space-between;align-items:center;margin-bottom:34px}.service-icon{width:40px;height:40px;display:grid;place-items:center;border-radius:10px;color:var(--cyan);background:rgba(94,234,212,.08);font-size:1.35rem}.service-number{color:#63728a;font-size:.72rem}.service-card h3,.product-info h3,.step h3{font:700 1.08rem Manrope;margin:0 0 12px}.service-card p,.product-info>p:not(.product-type),.step p{color:#94a3b8;font-size:.83rem;line-height:1.75;margin:0}.service-card>a,.product-info>a,.text-link{display:inline-block;margin-top:22px;color:#a9caff;font-size:.78rem;font-weight:700}.service-card>a span,.product-info>a span,.text-link span{color:var(--cyan);margin-left:6px}
  .products{background:#080d18}.product-grid{display:grid;grid-template-columns:repeat(4,1fr);gap:17px}.product-card{border:1px solid var(--line);border-radius:11px;overflow:hidden;background:#0e1727;transition:transform .25s,border-color .25s}.product-card:hover{transform:translateY(-5px);border-color:rgba(118,169,255,.4)}.product-visual{height:165px;position:relative;display:grid;place-items:center;overflow:hidden;background:radial-gradient(circle at 50% 50%,rgba(83,143,231,.28),transparent 56%),#14233a}.visual-2{background:radial-gradient(circle at 50% 50%,rgba(94,234,212,.18),transparent 60%),#10262c}.visual-3{background:radial-gradient(circle at 50% 50%,rgba(170,131,255,.23),transparent 60%),#201a35}.visual-4{background:radial-gradient(circle at 50% 50%,rgba(242,184,112,.2),transparent 60%),#2a211b}.product-mark{font:800 4rem Manrope;color:rgba(231,241,255,.92);z-index:1;text-shadow:0 8px 35px rgba(0,0,0,.25)}.visual-orbit{position:absolute;width:125px;height:125px;border:1px solid rgba(185,211,255,.25);border-radius:38%;transform:rotate(35deg)}.visual-caption{position:absolute;bottom:13px;left:15px;color:#aabbd4;font-size:.58rem;letter-spacing:.12em;text-transform:uppercase}.product-info{padding:21px}.product-type{color:var(--cyan);font-size:.66rem;letter-spacing:.1em;text-transform:uppercase;margin:0 0 9px}.product-info h3{font-size:1.2rem}.product-info>p:not(.product-type){min-height:88px}.product-footnote{color:#64738a;font-size:.72rem;margin-top:22px}
  .repo-heading{margin:55px 0 22px}.repo-heading h3{font:700 1.55rem Manrope;margin:9px 0}.repo-heading>p:last-child{color:#94a3b8;font-size:.85rem;margin:0}
  .repo-grid{display:grid;grid-template-columns:repeat(5,minmax(0,1fr));gap:13px}
  .repo-card{display:flex;flex-direction:column;min-height:220px;padding:19px;border:1px solid var(--line);border-radius:10px;background:linear-gradient(145deg,rgba(255,255,255,.035),rgba(255,255,255,.012));transition:transform .2s,border-color .2s}
  .repo-card:hover{transform:translateY(-3px);border-color:rgba(118,169,255,.4)}
  .repo-card-top{display:flex;align-items:center;justify-content:space-between;margin-bottom:22px}
  .repo-index{color:#71819a;font-size:.7rem;letter-spacing:.12em}.repo-mark{color:var(--cyan);font-size:1.05rem}
  .repo-card h3{font:700 .94rem Manrope;overflow-wrap:anywhere;margin:0 0 10px;color:#eaf2ff}
  .repo-card p{color:#94a3b8;font-size:.76rem;line-height:1.65;margin:0 0 18px;flex:1}
  .repo-card a{color:#a9caff;font-size:.74rem;font-weight:700}.repo-card a span{color:var(--cyan);margin-left:5px}
  .statement{padding:100px 0;background:linear-gradient(110deg,#101c30,#0b1423);border-top:1px solid var(--line);border-bottom:1px solid var(--line)}.statement-grid{display:grid;grid-template-columns:1.1fr .9fr;gap:90px;align-items:center}.statement h2,.contact-panel h2{font:750 clamp(2.2rem,4vw,3.7rem)/1.13 Manrope;letter-spacing:-.05em;margin:18px 0 0}.statement-copy p{color:#a5b2c6;line-height:1.9;font-size:.92rem;margin:0 0 17px}.statement-copy .text-link{margin-top:8px}
  .approach{background:#0b1220}.approach-grid{display:grid;grid-template-columns:.9fr 1.1fr;gap:90px}.approach .section-heading{margin:0}.steps{border-top:1px solid var(--line)}.step{display:grid;grid-template-columns:48px 1fr;gap:20px;padding:25px 0;border-bottom:1px solid var(--line)}.step>span{color:var(--cyan);font-size:.76rem;padding-top:3px}.step h3{margin-bottom:7px}.step p{max-width:450px}
  .technology{background:linear-gradient(110deg,#101c30,#0b1423);border-top:1px solid var(--line);border-bottom:1px solid var(--line)}.technology-grid{display:grid;grid-template-columns:1fr 1fr;gap:70px;align-items:center}.technology .section-heading{margin:0}.technology .section-heading h2{font:700 clamp(2rem,4vw,3.1rem)/1.1 Manrope;letter-spacing:-.045em;margin:14px 0}.technology .section-heading>p:not(.eyebrow){color:var(--muted);line-height:1.8}.technology-tags{display:flex;gap:12px;flex-wrap:wrap}.technology-tags span{padding:12px 16px;border:1px solid rgba(118,169,255,.23);border-radius:9px;background:rgba(118,169,255,.07);color:#c9d9ef;font-size:.82rem}.contact-section{padding:30px 0 100px;background:#0b1220}.contact-panel{border:1px solid rgba(139,183,255,.25);border-radius:15px;padding:55px 60px;display:flex;align-items:center;justify-content:space-between;gap:35px;background:radial-gradient(ellipse at 80% 10%,rgba(68,126,202,.18),transparent 55%),#111e32}.contact-intro{max-width:430px;align-self:flex-start}.contact-intro>p:last-of-type{color:#a5b2c6;line-height:1.7}.enquiry-form{width:min(100%,560px);display:flex;flex-direction:column;gap:15px}.enquiry-form label{display:flex;flex-direction:column;gap:7px;color:#d5e0f0;font-size:.76rem;font-weight:600}.enquiry-form input,.enquiry-form textarea{width:100%;border:1px solid rgba(158,184,222,.22);border-radius:7px;background:#0b1526;color:#f4f7fb;padding:12px 13px;font:400 .84rem 'DM Sans';outline:none;transition:border-color .2s}.enquiry-form input:focus,.enquiry-form textarea:focus{border-color:#8bb7ff}.enquiry-form textarea{resize:vertical;min-height:120px}.form-row{display:grid;grid-template-columns:1fr 1fr;gap:13px}.optional,.form-privacy{color:#8191a8;font-weight:400}.form-feedback{margin:0;color:#80e0c5;font-size:.82rem;line-height:1.5}.form-feedback.form-error{color:#ffaaa5}.submit-button{border:0;cursor:pointer;align-self:flex-start}.submit-button:disabled{opacity:.65;cursor:wait}.form-privacy{font-size:.68rem;margin:0}.contact-panel h2{font-size:clamp(2rem,4vw,3.1rem)}.contact-panel>div>p:last-child{color:#a5b2c6;line-height:1.7}.contact-actions{display:flex;flex-direction:column;align-items:flex-start;gap:15px;flex-shrink:0}.contact-email{font-size:.76rem;color:#9aabc2}
  footer{background:#070b13;border-top:1px solid var(--line)}.footer-main{display:flex;align-items:center;justify-content:space-between;padding:35px 0}.footer-main>p{color:#8291a8;font-size:.82rem}.footer-links{display:flex;gap:22px}.footer-links a{color:#9baac0;font-size:.77rem}.footer-links a:hover{color:white}.footer-bottom{border-top:1px solid var(--line);padding:18px 0 23px;display:flex;justify-content:space-between;color:#617087;font-size:.68rem}
  @media(max-width:1100px){.repo-grid{grid-template-columns:repeat(3,minmax(0,1fr))}}
  @media(max-width:1000px){.hero-grid{grid-template-columns:1fr 1fr;gap:10px}.hero-copy h1{font-size:clamp(2.8rem,6vw,4.2rem)}.service-grid,.product-grid{grid-template-columns:repeat(2,1fr)}.service-card:nth-child(2){border-right:0}.service-card:nth-child(-n+2){border-bottom:1px solid var(--line)}.product-info>p:not(.product-type){min-height:unset}.statement-grid,.approach-grid{gap:45px}.technology-grid{gap:35px}}
  @media(max-width:700px){.repo-grid{grid-template-columns:1fr}.repo-heading{margin-top:42px}.nav-wrap{height:68px}nav{display:none;position:absolute;top:68px;left:0;right:0;padding:20px 24px 25px;background:#0b1220;border-bottom:1px solid var(--line);flex-direction:column;align-items:stretch;gap:20px}nav.open{display:flex}.nav-contact{text-align:center}.menu-toggle{display:block}.hero{padding-top:65px}.hero-grid{grid-template-columns:1fr}.hero-copy h1{font-size:clamp(2.8rem,13vw,4.2rem)}.hero-art{max-width:420px;justify-self:center;margin-top:35px}.hero-bottom{margin-top:35px;flex-wrap:wrap;justify-content:center;line-height:2}.hero-bottom i{display:none}.hero-bottom span{margin:0 7px}.section-heading{margin-bottom:32px}.service-grid,.product-grid{grid-template-columns:1fr}.service-card{border-right:0;border-bottom:1px solid var(--line);min-height:unset}.service-card:last-child{border-bottom:0}.product-visual{height:190px}.statement{padding:75px 0}.statement-grid,.approach-grid,.technology-grid{grid-template-columns:1fr;gap:30px}.contact-section{padding-bottom:70px}.contact-panel{padding:34px 25px;align-items:flex-start;flex-direction:column}.enquiry-form{width:100%}.form-row{grid-template-columns:1fr}.footer-main{align-items:flex-start;flex-direction:column;gap:18px}.footer-main>p{margin:0}.footer-links{flex-wrap:wrap}.footer-bottom{gap:10px;flex-direction:column}}
</style>