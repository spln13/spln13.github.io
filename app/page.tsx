import Link from 'next/link';
import { listPosts } from '@/lib/api';
import { SiteFooter } from '@/components/SiteFooter';
import { SiteHeader } from '@/components/SiteHeader';

export const dynamic = 'force-dynamic';

export default async function Home() {
  const posts = await listPosts({ limit: 20 });
  const featured = posts.find((post) => post.slug === 'golang-priority-queue') || posts[0];
  const notes = posts.filter((post) => post.slug !== featured?.slug).slice(0, 8);
  return (
    <main>
      <SiteHeader active="posts" />
      <section className="hero" id="top">
        <div className="hero-copy">
          <p className="kicker">NAN LI · 个人数字花园</p>
          <h1>沿着问题生长，<br />记录每一条<span>旁枝。</span></h1>
          <p className="intro">这里收录 Golang、推荐系统、机器学习论文阅读与个人成长记录。文章彼此连接，也各自保留写下它时的声音。</p>
          <div className="hero-actions"><a className="primary-action" href="#writing">开始阅读 <span>↗</span></a><Link className="text-action" href="/garden">漫游知识图谱 <span>→</span></Link></div>
        </div>
        <div className="orbit-card" aria-label="站点内容概览">
          <div className="orbit orbit-one" /><div className="orbit orbit-two" /><div className="orbit orbit-three" />
          <span className="orbit-dot dot-one" /><span className="orbit-dot dot-two" /><span className="orbit-dot dot-three" />
          <div className="orbit-center"><strong>{posts.length}</strong><span>篇记录</span></div>
          <p className="orbit-label label-code">GOLANG</p><p className="orbit-label label-life">GROWTH</p><p className="orbit-label label-thought">ML NOTES</p>
        </div>
      </section>
      <section className="writing" id="writing">
        <div className="section-heading"><div><p>LATEST WRITING</p><h2>最近更新</h2></div><Link href="/timeline">沿时间线浏览 <span>→</span></Link></div>
        {featured && <article className="featured-card">
          <div className="featured-visual" aria-hidden="true"><span className="terminal-line line-a">$ go test ./...</span><span className="terminal-line line-b">connecting scattered thoughts</span><span className="terminal-line line-c">✓ note ready</span><span className="visual-number">GO</span></div>
          <div className="featured-copy"><p className="eyebrow">{featured.topics[0] || '随笔'} · {featured.readingTime || '阅读'}</p><h3>{featured.title}</h3><p>{featured.summary}</p><div className="tag-row">{featured.tags.map((tag) => <Link href={`/search?q=` + encodeURIComponent(tag)} key={tag}>#{tag}</Link>)}</div><Link className="read-link" href={`/posts/` + featured.slug}>阅读全文 <span>→</span></Link></div>
        </article>}
        <div className="note-grid">{notes.map((note) => <article className="note-card" key={note.slug}><div className="note-meta"><span>{(note.publishedAt || '').slice(5, 10).replace('-', '.')}</span><Link href={`/search?topic=` + encodeURIComponent(note.topics[0] || '')}>{note.topics[0] || '随笔'}</Link></div><h3>{note.title}</h3><p>{note.summary}</p><Link className="note-arrow" href={`/posts/` + note.slug} aria-label={`阅读：` + note.title}>↗</Link></article>)}</div>
      </section>
      <section className="about-strip"><p>BACKEND · RECOMMENDATION · MACHINE LEARNING</p><span><Link href="/rss.xml">RSS 订阅</Link> · <Link href="/about">关于作者</Link></span></section>
      <SiteFooter />
    </main>
  );
}
