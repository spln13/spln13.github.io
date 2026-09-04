export function SiteHeader({ active }: { active?: 'posts' | 'topics' | 'about' }) {
  return (
    <header className="site-header">
      <a className="brand" href="/" aria-label="旁枝首页"><span className="brand-mark">旁</span><span>旁枝</span></a>
      <nav aria-label="主导航">
        <a className={active === 'posts' ? 'active' : ''} href="/">文章</a>
        <a className={active === 'topics' ? 'active' : ''} href="/topics">专题</a>
        <a className={active === 'about' ? 'active' : ''} href="/about">关于</a>
      </nav>
      <a className="search-button" href="/search" aria-label="搜索文章"><span aria-hidden="true">⌕</span><span>搜索</span><kbd>⌘ K</kbd></a>
    </header>
  );
}
