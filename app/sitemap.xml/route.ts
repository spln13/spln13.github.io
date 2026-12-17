import { listPosts } from '@/lib/api';
export async function GET(request: Request) {
  const origin = process.env.PUBLIC_BASE_URL || new URL(request.url).origin; const posts = await listPosts({ limit: 100 });
  const urls = ['','/topics','/timeline','/garden','/about', ...posts.map((post) => '/posts/' + post.slug)];
  return new Response('<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">' + urls.map((path) => '<url><loc>' + origin + path + '</loc></url>').join('') + '</urlset>', { headers: { 'Content-Type': 'application/xml; charset=utf-8', 'Cache-Control': 'public, max-age=300' } });
}
