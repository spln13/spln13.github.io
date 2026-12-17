import Link from 'next/link';

export function SiteHeader({ active }: { active?: 'posts' | 'topics' | 'timeline' | 'garden' | 'about' }) {
  return (
    <header className="site-header">
      <Link className="brand" href="/" aria-label="旁枝首页"><span className="brand-mark">旁</span><span>旁枝</span></Link>
      <nav aria-label="主导航">
        <Link className={active === 'posts' ? 'active' : ''} href="/">文章</Link>
        <Link className={active === 'topics' ? 'active' : ''} href="/topics">专题</Link>
        <Link className={active === 'timeline' ? 'active' : ''} href="/timeline">时间线</Link>
        <Link className={active === 'garden' ? 'active' : ''} href="/garden">图谱</Link>
        <Link className={active === 'about' ? 'active' : ''} href="/about">关于</Link>
      </nav>
      <Link className="search-button" href="/search" aria-label="搜索文章"><span aria-hidden="true">⌕</span><span>搜索</span><kbd>⌘ K</kbd></Link>
    </header>
  );
}
