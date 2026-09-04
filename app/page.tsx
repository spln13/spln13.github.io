const featured = {
  eyebrow: '工程手记 · 8 分钟阅读',
  title: '把复杂系统，写成可以理解的故事',
  summary:
    '关于后端工程、工具创造和漫长生活的个人记录。这里保存那些值得被反复推敲的技术决定，也保存偶尔偏离主线的灵感。',
  tags: ['Golang', '系统设计', '随笔'],
};

const notes = [
  { date: '08.28', title: '一次 PostgreSQL 查询优化的完整复盘', summary: '从 1.8 秒到 34 毫秒：执行计划、索引选择与几个错误直觉。', tag: '数据库' },
  { date: '08.16', title: '我如何整理一套趁手的 Python 工具箱', summary: '脚本、自动化与小工具，不必成为另一个需要维护的大项目。', tag: 'Python' },
  { date: '07.30', title: '离开屏幕以后，去山里走两天', summary: '一些照片、声音和关于注意力的短句。', tag: '生活' },
];

export default function Home() {
  return (
    <main>
      <SiteHeader active="posts" />

      <section className="hero" id="top">
        <div className="hero-copy">
          <p className="kicker">SIDE NOTES · 个人数字花园</p>
          <h1>沿着问题生长，<br />记录每一条<span>旁枝。</span></h1>
          <p className="intro">我是一名后端工程师，在 Golang、Python 和真实世界之间来回穿行。这里写技术，也写那些无法被代码完整描述的部分。</p>
          <div className="hero-actions"><a className="primary-action" href="#writing">开始阅读 <span>↗</span></a><a className="text-action" href="#about">认识我 <span>→</span></a></div>
        </div>
        <div className="orbit-card" aria-label="站点内容概览">
          <div className="orbit orbit-one" /><div className="orbit orbit-two" /><div className="orbit orbit-three" />
          <span className="orbit-dot dot-one" /><span className="orbit-dot dot-two" /><span className="orbit-dot dot-three" />
          <div className="orbit-center"><strong>42</strong><span>篇记录</span></div>
          <p className="orbit-label label-code">CODE</p><p className="orbit-label label-life">LIFE</p><p className="orbit-label label-thought">THOUGHT</p>
        </div>
      </section>

      <section className="writing" id="writing">
        <div className="section-heading"><div><p>FEATURED</p><h2>最近在写</h2></div><a href="#all">查看全部文章 <span>→</span></a></div>
        <article className="featured-card">
          <div className="featured-visual" aria-hidden="true">
            <span className="terminal-line line-a">$ go run curiosity.go</span><span className="terminal-line line-b">compiling questions...</span><span className="terminal-line line-c">✓ still learning</span><span className="visual-number">01</span>
          </div>
          <div className="featured-copy">
            <p className="eyebrow">{featured.eyebrow}</p><h3>{featured.title}</h3><p>{featured.summary}</p>
            <div className="tag-row">{featured.tags.map((tag) => <a href="#topics" key={tag}>#{tag}</a>)}</div>
            <a className="read-link" href="/posts/building-understanding">阅读全文 <span>→</span></a>
          </div>
        </article>
        <div className="note-grid" id="all">
          {notes.map((note) => (
            <article className="note-card" key={note.title}>
              <div className="note-meta"><span>{note.date}</span><a href={`/search?q=${encodeURIComponent(note.tag)}`}>#{note.tag}</a></div><h3>{note.title}</h3><p>{note.summary}</p><a className="note-arrow" href="/posts/building-understanding" aria-label={`阅读：${note.title}`}>↗</a>
            </article>
          ))}
        </div>
      </section>

      <section className="about-strip" id="about"><p>BUILDING THINGS, WRITING THOUGHTS.</p><span>目前生活在上海，持续学习，也保持好奇。</span></section><SiteFooter />
    </main>
  );
}
import { SiteFooter } from '@/components/SiteFooter';
import { SiteHeader } from '@/components/SiteHeader';
