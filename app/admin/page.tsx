import { posts } from '@/app/data';

const stats = [{ label: '已发布', value: String(posts.length), delta: '已从旧站迁入' }, { label: '专题', value: '3', delta: '论文 · 工程 · 成长' }, { label: '媒体', value: '15', delta: '旧站图片' }];
const drafts = posts.slice(0, 4).map((post) => ({ ...post, status: '已发布', displayDate: post.date }));

export default function AdminPage() {
  return (
    <main className="admin-shell"><aside className="admin-sidebar"><a className="brand admin-brand" href="/"><span className="brand-mark">旁</span><span>旁枝 Admin</span></a><nav><a className="active" href="/admin">总览</a><a href="#posts">文章</a><a href="#topics">专题与标签</a><a href="#media">媒体库</a><a href="#profile">个人资料</a><a href="#settings">站点设置</a></nav><a className="admin-back" href="/">← 返回网站</a></aside>
      <section className="admin-main"><header><div><p>2026 年 9 月 4 日</p><h1>早上好，继续写点什么。</h1></div><a href="#new" className="admin-new">＋ 新建文章</a></header>
        <div className="admin-stats">{stats.map((stat) => <div key={stat.label}><span>{stat.label}</span><strong>{stat.value}</strong><em>{stat.delta}</em></div>)}</div>
        <section className="admin-panel" id="posts"><div className="admin-panel-head"><div><p>LATEST WRITING</p><h2>最近文章</h2></div><a href="/search">查看全部</a></div><div>{drafts.map((draft) => <a className="draft-row" href={`/posts/${draft.slug}`} key={draft.title}><span className={`status status-${draft.status}`}>{draft.status}</span><strong>{draft.title}</strong><em>{draft.displayDate}</em><b>•••</b></a>)}</div></section>
        <section className="admin-compose" id="new"><div><p>QUICK DRAFT</p><h2>捕捉一个新想法</h2></div><input aria-label="文章标题" placeholder="文章标题" /><textarea aria-label="Markdown 内容" placeholder="从 Markdown 开始…" rows={6} /><div><button type="button">保存草稿</button><button className="admin-publish" type="button">进入编辑器 →</button></div></section>
      </section>
    </main>
  );
}
