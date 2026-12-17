import Link from 'next/link';
import { getTimeline } from '@/lib/api';
import { SiteHeader } from '@/components/SiteHeader';
import { SiteFooter } from '@/components/SiteFooter';

export const dynamic = 'force-dynamic';

export default async function TimelinePage() {
  const items = await getTimeline();
  const years = Map.groupBy(items, (item) => item.date.slice(0, 4));
  return <main><SiteHeader active="timeline" /><section className="page-intro"><p className="kicker">WRITING THROUGH TIME</p><h1>写作时间线</h1><p>沿着时间回看，那些问题如何慢慢长成现在的样子。</p></section>
    <section className="timeline">{[...years].map(([year, posts]) => <div className="timeline-year" key={year}><div className="timeline-year-label"><strong>{year}</strong><span>{posts.length} 篇</span></div><div>{posts.map((post) => <Link href={`/posts/` + post.slug} className="timeline-entry" key={post.slug}><time>{post.date.slice(5, 10).replace('-', '.')}</time><div><span>{post.topics.join(' · ')}</span><h2>{post.title}</h2><p>{post.summary}</p></div><b>↗</b></Link>)}</div></div>)}</section><SiteFooter /></main>;
}
