import type { PageLoad } from './$types';

const projects = {
  touchin: {
    name: 'TouchIn',
    category: 'Business operations',
    summary: 'Inventory and sales management for businesses operating across multiple branches.',
    overview: 'TouchIn is an inventory management platform focused on helping teams organise products, branches and day-to-day stock and sales activity in one place.',
    focus: ['Multi-branch stock visibility', 'Product and branch organisation', 'Sales activity and operational reporting'],
    github: 'https://github.com/devnabibia/TouchIn',
    mark: 'T'
  },
  wschat: {
    name: 'WSChat',
    category: 'Communication',
    summary: 'A real-time communication experience for conversations across voice, video and messaging.',
    overview: 'WSChat explores the engineering behind responsive communication experiences, bringing real-time messaging together with voice and video communication.',
    focus: ['Real-time messaging', 'Voice and video communication', 'Responsive conversation experience'],
    github: 'https://github.com/devnabibia/wschat',
    mark: 'W'
  },
  fursa: {
    name: 'Fursa',
    category: 'Opportunity marketplace',
    summary: 'A Kenya-focused marketplace designed to connect people with work opportunities.',
    overview: 'Fursa is a marketplace concept built around making it easier for people to discover opportunities and for businesses to connect with talent.',
    focus: ['Opportunity discovery', 'Talent and business connections', 'Marketplace workflows'],
    github: 'https://github.com/devnabibia/Fursa',
    mark: 'F'
  },
  'finance-tracker': {
    name: 'Finance Tracker',
    category: 'Personal finance',
    summary: 'A personal finance application for organising income, expenses and everyday financial activity.',
    overview: 'Finance Tracker focuses on giving individuals a straightforward place to record and review their financial activity, with an emphasis on clarity and usability.',
    focus: ['Income and expense tracking', 'Personal financial activity overview', 'Account-based user experience'],
    github: 'https://github.com/devnabibia/finance_tracker',
    mark: 'F'
  }
} as const;

export const load: PageLoad = ({ params }) => ({
  project: projects[params.slug as keyof typeof projects] ?? null
});
