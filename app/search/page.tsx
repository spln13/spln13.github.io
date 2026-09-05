import { posts } from '@/app/data';
import { legacyMarkdown } from '@/app/legacy-content';
import { SiteFooter } from '@/components/SiteFooter';
import { SiteHeader } from '@/components/SiteHeader';

export default async function SearchPage({ searchParams }: { searchParams: Promise<{ q?: string; topic?: string }> }) {
  const params = await searchParams;
  const term = (params.q || '').trim().toLowerCase();
  const topic = params.topic || '';
  const results = posts.filter((post) => {
    const haystack = [post.title, post.summary, post.topic, ...post.tags, legacyMarkdown[post.slug] || ''].join(' ').toLowerCase();
    return (!term || haystack.includes(term)) && (!topic || post.topic === topic);
  });
  return (
    <main><SiteHeader />
      <section className="search-page"><p className="kicker">SEARCH THE NOTES</p><h1>搜索文章</h1>
        <form className="search-form"><label className="sr-only" htmlFor="q">关键词</label><input id="q" name="q" defaultValue={params.q} placeholder="输入标题、正文或标签…" autoFocus /><button type="submit">搜索</button></form>
        <div className="search-summary">{term || topic ? `找到 ${results.length} 篇相关记录` : '输入关键词，或者浏览全部记录'}</div>
        <div className="result-list">{results.map((post) => <a className="result-row" href={`/posts/${post.slug}`} key={post.slug}><div><span>{post.topic} · {post.readingTime}</span><h2>{post.title}</h2><p>{post.summary}</p></div><div className="result-tags">{post.tags.map((tag) => <em key={tag}>#{tag}</em>)}</div><b>→</b></a>)}</div>
      </section><SiteFooter />
    </main>
  );
}
