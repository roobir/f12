// The invented world of the demo: who signs in, which apps there are, and how much they are used.
export const administrator = { name: 'anna', password: 'a demo password' };

// name, hostname, port, servers, attack filter, requests per second, usual milliseconds
export const apps = [
  { id: 'photos', name: 'Photos', port: 3001, servers: 2, mode: 'block', rate: 14, ms: 35, paths: ['/', '/albums/summer', '/thumb/18.jpg', '/thumb/19.jpg', '/api/timeline'] },
  { id: 'git', name: 'Git', port: 3002, servers: 1, mode: 'block', rate: 9, ms: 22, paths: ['/', '/team/website', '/team/website/commits', '/api/v1/user'] },
  { id: 'shop', name: 'Shop', port: 3003, servers: 3, mode: 'block', rate: 22, ms: 48, paths: ['/', '/product/42', '/product/7', '/cart', '/search?q=lamp'] },
  { id: 'wiki', name: 'Wiki', port: 3004, servers: 1, mode: 'learn', rate: 6, ms: 18, paths: ['/', '/page/onboarding', '/page/holidays', '/search?q=printer'] },
  { id: 'calendar', name: 'Calendar', port: 3005, servers: 1, mode: 'block', rate: 4, ms: 12, paths: ['/', '/week/52', '/api/events'] },
  { id: 'mail', name: 'Webmail', port: 3006, servers: 2, mode: 'block', rate: 7, ms: 28, paths: ['/', '/inbox', '/api/unread'] },
];

// The app that the tour adds. It runs, but has no site yet.
export const newcomer = { id: 'recipes', name: 'Recipes', port: 3007, servers: 1, ms: 15 };

export const hostOf = (app) => `${app.id}.example.com`;
export const pick = (list) => list[Math.floor(Math.random() * list.length)];
export const sleep = (ms) => new Promise((done) => setTimeout(done, ms));
