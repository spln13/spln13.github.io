export function GET(request: Request) {
  const origin = process.env.PUBLIC_BASE_URL || new URL(request.url).origin;
  return new Response('User-agent: *\nAllow: /\nDisallow: /admin\nSitemap: ' + origin + '/sitemap.xml\n', { headers: { 'Content-Type': 'text/plain; charset=utf-8' } });
}
