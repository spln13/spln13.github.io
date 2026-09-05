import { posts } from '@/app/data';
import { SiteFooter } from '@/components/SiteFooter';
import { SiteHeader } from '@/components/SiteHeader';

const featured = posts.find((post) => post.slug === 'golang-priority-queue')!;
const notes = posts.filter((post) => post.slug !== featured.slug).slice(0, 6);

export default function Home() {
  return (
    <main>
      <SiteHeader active="posts" />
      <section className="hero" id="top">
        <div className="hero-copy">
          <p className="kicker">NAN LI · 个人数字花园</p>
          <h1>沿着问题生长，<br />记录每一条<span>旁枝。</span></h1>
          <p className="intro">我是 Nan Li，一名专注推荐系统架构与后端开发的工程师。这里收录 Golang、机器学习论文阅读与个人成长记录。</p>
          <div className="hero-actions"><a className="primary-action" href="#writing">开始阅读 <span>↗</span></a><a className="text-action" href="/about">认识我 <span>→</span></a></div>
        </div>
        <div className="orbit-card" aria-label="站点内容概览">
          <div className="orbit orbit-one" /><div className="orbit orbit-two" /><div className="orbit orbit-three" />
          <span className="orbit-dot dot-one" /><span className="orbit-dot dot-two" /><span className="orbit-dot dot-three" />
          <div className="orbit-center"><strong>{posts.length}</strong><span>篇记录</span></div>
          <p className="orbit-label label-code">GOLANG</p><p className="orbit-label label-life">GROWTH</p><p className="orbit-label label-thought">ML NOTES</p>
        </div>
      </section>

      <section className="writing" id="writing">
        <div className="section-heading"><div><p>FROM THE ARCHIVE</p><h2>从旧站迁来的文章</h2></div><a href="/search">查看全部文章 <span>→</span></a></div>
        <article className="featured-card">
          <div className="featured-visual" aria-hidden="true"><span className="terminal-line line-a">$ go test ./...</span><span className="terminal-line line-b">heap: ordered by Less(i, j)</span><span className="terminal-line line-c">✓ data structure ready</span><span className="visual-number">GO</span></div>
          <div className="featured-copy">
            <p className="eyebrow">{featured.topic} · {featured.readingTime}</p><h3>{featured.title}</h3><p>{featured.summary}</p>
            <div className="tag-row">{featured.tags.map((tag) => <a href={`/search?q=${encodeURIComponent(tag)}`} key={tag}>#{tag}</a>)}</div>
            <a className="read-link" href={`/posts/${featured.slug}`}>阅读全文 <span>→</span></a>
          </div>
        </article>
        <div className="note-grid" id="all">
          {notes.map((note) => (
            <article className="note-card" key={note.slug}>
              <div className="note-meta"><span>{note.date.slice(5).replace('-', '.')}</span><a href={`/search?topic=${encodeURIComponent(note.topic)}`}>{note.topic}</a></div><h3>{note.title}</h3><p>{note.summary}</p><a className="note-arrow" href={`/posts/${note.slug}`} aria-label={`阅读：${note.title}`}>↗</a>
            </article>
          ))}
        </div>
      </section>
      <section className="about-strip" id="about"><p>BACKEND · RECOMMENDATION · MACHINE LEARNING</p><span>上海 · 持续学习韩语，也保持好奇。</span></section><SiteFooter />
    </main>
  );
}
