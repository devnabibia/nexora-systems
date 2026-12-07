import { useMemo, useState, type FormEvent } from 'react';
import './project-planner.css';

type Scope = 'website' | 'web-app' | 'api' | 'automation' | 'consulting';
type Budget = 'under-1000' | '1000-5000' | '5000-15000' | '15000-plus' | 'not-sure';
type Timeline = 'urgent' | 'month' | 'quarter' | 'flexible';

const scopeLabels: Record<Scope, string> = {
  website: 'Business website',
  'web-app': 'Web application or platform',
  api: 'Backend or API development',
  automation: 'Business process automation',
  consulting: 'Technical consulting'
};

const budgetLabels: Record<Budget, string> = {
  'under-1000': 'Under $1,000',
  '1000-5000': '$1,000–$5,000',
  '5000-15000': '$5,000–$15,000',
  '15000-plus': '$15,000+',
  'not-sure': 'Not sure yet'
};

const timelineLabels: Record<Timeline, string> = {
  urgent: 'As soon as possible',
  month: 'Within a month',
  quarter: 'Within 1–3 months',
  flexible: 'Flexible'
};

export default function ProjectPlanner() {
  const [scope, setScope] = useState<Scope>('web-app');
  const [budget, setBudget] = useState<Budget>('not-sure');
  const [timeline, setTimeline] = useState<Timeline>('quarter');
  const [details, setDetails] = useState('');
  const [submitted, setSubmitted] = useState(false);

  const recommendation = useMemo(() => {
    if (scope === 'consulting') return 'Discovery and technical advisory';
    if (scope === 'website') return 'A focused website delivery';
    if (scope === 'api' || scope === 'automation') return 'A backend-first delivery';
    return 'A phased product build';
  }, [scope]);

  const emailHref = useMemo(() => {
    const body = [
      'Hello Nexora Systems,',
      '',
      'I used the project planner and would like to discuss:',
      `Project: ${scopeLabels[scope]}`,
      `Budget: ${budgetLabels[budget]}`,
      `Timeline: ${timelineLabels[timeline]}`,
      `Suggested approach: ${recommendation}`,
      '',
      'Project details:',
      details.trim() || 'I would like to discuss the requirements.'
    ].join('\n');
    return `mailto:nangendodennis@gmail.com?subject=${encodeURIComponent('New project brief — Nexora Systems')}&body=${encodeURIComponent(body)}`;
  }, [scope, budget, timeline, recommendation, details]);

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setSubmitted(true);
  }

  return (
    <section className="planner-shell" aria-labelledby="planner-title">
      <div className="planner-heading">
        <span className="planner-kicker">PROJECT DISCOVERY</span>
        <h2 id="planner-title">Shape your project brief.</h2>
        <p>Share a few details to get a useful starting point for your conversation with Nexora. This planner does not create a quote or commit you to a project.</p>
      </div>
      <form className="planner-form" onSubmit={handleSubmit}>
        <fieldset>
          <legend>01 / What are you looking to build?</legend>
          <div className="planner-options">
            {(Object.entries(scopeLabels) as [Scope, string][]).map(([value, label]) => (
              <label className={scope === value ? 'planner-choice selected' : 'planner-choice'} key={value}>
                <input type="radio" name="scope" value={value} checked={scope === value} onChange={() => { setScope(value); setSubmitted(false); }} />
                <span>{label}</span>
              </label>
            ))}
          </div>
        </fieldset>
        <div className="planner-two-col">
          <label className="planner-field">
            <span>02 / Indicative budget</span>
            <select value={budget} onChange={(event) => { setBudget(event.target.value as Budget); setSubmitted(false); }}>
              {(Object.entries(budgetLabels) as [Budget, string][]).map(([value, label]) => <option key={value} value={value}>{label}</option>)}
            </select>
          </label>
          <label className="planner-field">
            <span>03 / Preferred timeline</span>
            <select value={timeline} onChange={(event) => { setTimeline(event.target.value as Timeline); setSubmitted(false); }}>
              {(Object.entries(timelineLabels) as [Timeline, string][]).map(([value, label]) => <option key={value} value={value}>{label}</option>)}
            </select>
          </label>
        </div>
        <label className="planner-field">
          <span>04 / A little context <small>(optional)</small></span>
          <textarea value={details} onChange={(event) => { setDetails(event.target.value); setSubmitted(false); }} maxLength={1200} rows={4} placeholder="What problem are you trying to solve? Who will use the product? Any important requirements?" />
          <small className="planner-count">{details.length}/1200</small>
        </label>
        <button className="planner-submit" type="submit">Build my project brief <span>↗</span></button>
      </form>
      {submitted && (
        <div className="planner-result" role="status">
          <span className="planner-kicker">YOUR STARTING POINT</span>
          <h3>{recommendation}</h3>
          <dl>
            <div><dt>Project</dt><dd>{scopeLabels[scope]}</dd></div>
            <div><dt>Budget</dt><dd>{budgetLabels[budget]}</dd></div>
            <div><dt>Timeline</dt><dd>{timelineLabels[timeline]}</dd></div>
          </dl>
          <p>Nexora can refine the scope, milestones and delivery approach with you during a discovery conversation.</p>
          <a href={emailHref}>Email this brief to Nexora <span>↗</span></a>
        </div>
      )}
      <p className="planner-disclaimer">No account required. Your answers stay in this browser until you choose to email the brief.</p>
    </section>
  );
}
