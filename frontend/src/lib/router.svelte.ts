// Minimal hash router: "#/ips" -> route.path === "/ips". No server-side fallback needed.
const read = () => location.hash.replace(/^#/, '') || '/';

export const route = $state({ path: read() });

window.addEventListener('hashchange', () => {
  route.path = read();
});

export function navigate(path: string) {
  location.hash = path;
}
