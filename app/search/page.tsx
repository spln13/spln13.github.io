import Link from 'next/link';
import { listPosts } from '@/lib/api';
import { SiteFooter } from '@/components/SiteFooter';
import { SiteHeader } from '@/components/SiteHeader';

export const dynamic = 'force-dynamic';

export default async function SearchPage({ searchParams }: { searchParams: Promise<{ q?: string; topic?: string; tag?: string }> }) {
  const params = await searchParams;
  const items = await listPosts({ q: params.q, topic: params.topic, tag: params.tag });
  const filtered = Boolean(params.q || params.topic || params.tag);
  return <main><SiteHeader />
    <section className="search-page"><p className="kicker">SEARCH THE NOTES</p><h1>搜索文章</h1>
      <form className="search-form"><label className="sr-only" htmlFor="q">关键词</label><input id="q" name="q" defaultValue={params.q} placeholder="输入标题、正文或标签…" autoFocus /><button type="submit">搜索</button></form>
      <div className="search-summary">{filtered ? '找到 ' + items.length + ' 篇相关记录' : '输入关键词，或者浏览全部记录'}</div>
      <div className="result-list">{items.map((post) => <Link className="result-row" href={`/posts/` + post.slug} key={post.slug}><div><span>{post.topics[0] || '随笔'} · {(post.publishedAt || '').slice(0, 10)}</span><h2>{post.title}</h2><p>{post.summary}</p></div><div className="result-tags">{post.tags.map((tag) => <em key={tag}>#{tag}</em>)}</div><b>→</b></Link>)}</div>
    </section><SiteFooter />
  </main>;
}
