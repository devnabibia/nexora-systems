import { useMemo, useState, type FormEvent } from 'react';
import './project-planner.css';

type Scope = 'website' | 'web-app' | 'mobile-app' | 'ecommerce' | 'api' | 'automation' | 'integration' | 'consulting';
type Budget = 'under-50k' | '50k-150k' | '150k-500k' | '500k-1.5m' | 'over-1.5m' | 'not-sure';
type Timeline = 'urgent' | 'month' | 'quarter' | 'six-months' | 'flexible';

const API = (import.meta.env.VITE_API_BASE_URL || 'https://nexora-api-7p2e.onrender.com').replace(/\/+$/, '');

const scopeLabels: Record<Scope, string> = {
  website: 'Business website',
  'web-app': 'Web application or business platform',
  'mobile-app': 'Mobile application',
  ecommerce: 'E-commerce or online ordering',
  api: 'Backend system or API',
  automation: 'Business process automation',
  integration: 'System integration',
  consulting: 'Technical consulting or architecture review'
};

const budgetLabels: Record<Budget, string> = {
  'under-50k': 'Under KSh 50,000',
  '50k-150k': 'KSh 50,000 – 150,000',
  '150k-500k': 'KSh 150,000 – 500,000',
  '500k-1.5m': 'KSh 500,000 – 1.5 million',
  'over-1.5m': 'Above KSh 1.5 million',
  'not-sure': 'Not sure — help me estimate'
};

const timelineLabels: Record<Timeline, string> = {
  urgent: 'As soon as possible',
  month: 'Within 1 month',
  quarter: '1–3 months',
  'six-months': '3–6 months',
  flexible: 'Flexible / to be discussed'
};

function buildRecommendation(scope: Scope) {
  if (scope === 'consulting') return 'Discovery and technical advisory';
  if (scope === 'website' || scope === 'ecommerce') return 'A focused digital experience';
  if (scope === 'api' || scope === 'automation' || scope === 'integration') return 'A backend-first delivery';
  if (scope === 'mobile-app') return 'A mobile-first product build';
  return 'A phased product build';
}

export default function ProjectPlanner() {
  const [scope, setScope] = useState<Scope>('web-app');
  const [budget, setBudget] = useState<Budget>('not-sure');
  const [timeline, setTimeline] = useState<Timeline>('quarter');
  const [name, setName] = useState('');
  const [email, setEmail] = useState('');
  const [company, setCompany] = useState('');
  const [details, setDetails] = useState('');
  const [busy, setBusy] = useState(false);
  const [submitted, setSubmitted] = useState(false);
  const [error, setError] = useState('');

  const recommendation = useMemo(() => buildRecommendation(scope), [scope]);

  const projectMessage = useMemo(() => [
    'PROJECT PLANNER SUBMISSION',
    '',
    `Project type: ${scopeLabels[scope]}`,
    `Indicative budget: ${budgetLabels[budget]}`,
    `Preferred timeline: ${timelineLabels[timeline]}`,
    `Suggested starting approach: ${recommendation}`,
    '',
    'Project context:',
    details.trim() || 'The client would like to discuss requirements and next steps.'
  ].join('\n'), [scope, budget, timeline, recommendation, details]);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy(true);
    setError('');
    try {
      const response = await fetch(`${API}/api/v1/contact`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          name: name.trim(),
          email: email.trim(),
          company: company.trim(),
          subject: `Project plan: ${scopeLabels[scope]}`,
          message: projectMessage
        })
      });
      const data = await response.json().catch(() => ({}));
      if (!response.ok) throw new Error(data.error || 'We could not submit your project brief. Please try again.');
      setSubmitted(true);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Something went wrong. Please try again.');
    } finally {
      setBusy(false);
    }
  }

  return (
    <section className="planner-shell" aria-labelledby="planner-title">
      <div className="planner-heading">
        <span className="planner-kicker">PROJECT DISCOVERY</span>
        <h2 id="planner-title">Turn your idea into a workable plan.</h2>
        <p>Tell us what you want to achieve. We’ll organise the brief, understand your constraints and use it to guide a practical discovery conversation — with no commitment to proceed.</p>
      </div>

      {submitted ? (
        <div className="planner-result planner-success" role="status">
          <span className="planner-kicker">BRIEF RECEIVED</span>
          <h3>Thanks, {name.trim().split(/\s+/)[0]}. We have your starting brief.</h3>
          <p>Your project details have been sent to the Nabibia Systems team. We’ll use them to prepare for a more focused conversation.</p>
          <dl>
            <div><dt>Project</dt><dd>{scopeLabels[scope]}</dd></div>
            <div><dt>Budget range</dt><dd>{budgetLabels[budget]}</dd></div>
            <div><dt>Timeline</dt><dd>{timelineLabels[timeline]}</dd></div>
          </dl>
          <button className="planner-submit" type="button" onClick={() => setSubmitted(false)}>Edit this brief</button>
        </div>
      ) : (
        <form className="planner-form" onSubmit={handleSubmit}>
          <fieldset>
            <legend><span>01</span> What are you looking to build?</legend>
            <div className="planner-options">
              {(Object.entries(scopeLabels) as [Scope, string][]).map(([value, label]) => (
                <label className={scope === value ? 'planner-choice selected' : 'planner-choice'} key={value}>
                  <input type="radio" name="scope" value={value} checked={scope === value} onChange={() => setScope(value)} />
                  <span>{label}</span>
                </label>
              ))}
            </div>
          </fieldset>

          <div className="planner-two-col">
            <label className="planner-field">
              <span><b>02</b> Indicative project budget</span>
              <select value={budget} onChange={event => setBudget(event.target.value as Budget)}>
                {(Object.entries(budgetLabels) as [Budget, string][]).map(([value, label]) => <option key={value} value={value}>{label}</option>)}
              </select>
              <small>This is only to help us suggest a realistic scope.</small>
            </label>
            <label className="planner-field">
              <span><b>03</b> When would you like to start?</span>
              <select value={timeline} onChange={event => setTimeline(event.target.value as Timeline)}>
                {(Object.entries(timelineLabels) as [Timeline, string][]).map(([value, label]) => <option key={value} value={value}>{label}</option>)}
              </select>
            </label>
          </div>

          <label className="planner-field">
            <span><b>04</b> What should we know about the project? <small>(optional)</small></span>
            <textarea value={details} onChange={event => setDetails(event.target.value)} maxLength={3000} rows={5} placeholder="What problem are you solving? Who will use it? Which features are essential? Do you have an existing system, preferred technology or reference product?" />
            <small className="planner-count">{details.length}/3000</small>
          </label>

          <div className="planner-contact">
            <div><span className="planner-kicker">ALMOST THERE</span><h3>Where can we reach you?</h3><p>We’ll only use these details to follow up about this project.</p></div>
            <div className="planner-two-col">
              <label className="planner-field"><span>Your name</span><input required minLength={2} maxLength={100} autoComplete="name" value={name} onChange={event => setName(event.target.value)} placeholder="Your full name" /></label>
              <label className="planner-field"><span>Email address</span><input required type="email" maxLength={254} autoComplete="email" value={email} onChange={event => setEmail(event.target.value)} placeholder="you@example.com" /></label>
            </div>
            <label className="planner-field"><span>Business or organisation <small>(optional)</small></span><input maxLength={120} autoComplete="organization" value={company} onChange={event => setCompany(event.target.value)} placeholder="Company name" /></label>
          </div>

          {error && <p className="planner-error" role="alert">{error}</p>}
          <button className="planner-submit" type="submit" disabled={busy}>{busy ? 'Sending your brief…' : 'Submit project brief'} <span>↗</span></button>
          <p className="planner-disclaimer">Submitting sends your brief securely to Nabibia Systems for follow-up. Budget ranges are indicative, not a quotation.</p>
        </form>
      )}

      <div className="planner-next-steps">
        <h3>What happens next?</h3>
        <ol>
          <li><b>Review</b><span>We read your goals, constraints and project context.</span></li>
          <li><b>Discovery</b><span>We clarify requirements, users and what success should look like.</span></li>
          <li><b>Proposal</b><span>If there’s a fit, we outline scope, milestones and a delivery estimate.</span></li>
        </ol>
      </div>
    </section>
  );
}
