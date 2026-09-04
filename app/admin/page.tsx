const stats = [{ label: '已发布', value: '42', delta: '+3 本月' }, { label: '草稿', value: '6', delta: '2 篇待续' }, { label: '媒体', value: '128', delta: '1.8 GB' }];
const drafts = [{ title: 'Go context：那些容易被忽略的取消边界', status: '草稿', date: '刚刚自动保存' }, { title: '个人网站的第一年', status: '定时发布', date: '09 月 12 日' }, { title: '从一次慢查询开始', status: '已发布', date: '09 月 01 日' }];

export default function AdminPage() {
  return (
    <main className="admin-shell"><aside className="admin-sidebar"><a className="brand admin-brand" href="/"><span className="brand-mark">旁</span><span>旁枝 Admin</span></a><nav><a className="active" href="/admin">总览</a><a href="#posts">文章</a><a href="#topics">专题与标签</a><a href="#media">媒体库</a><a href="#profile">个人资料</a><a href="#settings">站点设置</a></nav><a className="admin-back" href="/">← 返回网站</a></aside>
      <section className="admin-main"><header><div><p>2026 年 9 月 4 日</p><h1>早上好，继续写点什么。</h1></div><a href="#new" className="admin-new">＋ 新建文章</a></header>
        <div className="admin-stats">{stats.map((stat) => <div key={stat.label}><span>{stat.label}</span><strong>{stat.value}</strong><em>{stat.delta}</em></div>)}</div>
        <section className="admin-panel" id="posts"><div className="admin-panel-head"><div><p>LATEST WRITING</p><h2>最近文章</h2></div><button type="button">查看全部</button></div><div>{drafts.map((draft) => <a className="draft-row" href="#editor" key={draft.title}><span className={`status status-${draft.status}`}>{draft.status}</span><strong>{draft.title}</strong><em>{draft.date}</em><b>•••</b></a>)}</div></section>
        <section className="admin-compose" id="new"><div><p>QUICK DRAFT</p><h2>捕捉一个新想法</h2></div><input aria-label="文章标题" placeholder="文章标题" /><textarea aria-label="Markdown 内容" placeholder="从 Markdown 开始…" rows={6} /><div><button type="button">保存草稿</button><button className="admin-publish" type="button">进入编辑器 →</button></div></section>
      </section>
    </main>
  );
}
