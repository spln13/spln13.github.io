import { listPosts, getSettings } from '@/lib/api';
const escape = (value: string) => value.replaceAll('&','&amp;').replaceAll('<','&lt;').replaceAll('>','&gt;').replaceAll('"','&quot;');
export async function GET(request: Request) {
  const api = process.env.API_INTERNAL_URL?.replace(/\/$/,'');
  if (api) { try { const response = await fetch(api + '/api/rss.xml', { cache: 'no-store' }); if (response.ok) return new Response(await response.text(), { headers: { 'Content-Type': 'application/rss+xml; charset=utf-8' } }); } catch {} }
  const origin = process.env.PUBLIC_BASE_URL || new URL(request.url).origin; const [posts, settings] = await Promise.all([listPosts({ limit: 50 }), getSettings()]);
  const items = posts.map((post) => '<item><title>' + escape(post.title) + '</title><link>' + origin + '/posts/' + post.slug + '</link><guid>' + origin + '/posts/' + post.slug + '</guid><description>' + escape(post.summary) + '</description><pubDate>' + new Date(post.publishedAt || Date.now()).toUTCString() + '</pubDate></item>').join('');
  return new Response('<?xml version="1.0" encoding="UTF-8"?><rss version="2.0"><channel><title>' + escape(settings.siteTitle) + '</title><link>' + origin + '</link><description>' + escape(settings.siteDescription) + '</description><language>zh-CN</language>' + items + '</channel></rss>', { headers: { 'Content-Type': 'application/rss+xml; charset=utf-8', 'Cache-Control': 'public, max-age=300' } });
}
