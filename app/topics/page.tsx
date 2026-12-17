import Link from 'next/link';
import { getTopics } from '@/lib/api';
import { SiteFooter } from '@/components/SiteFooter';
import { SiteHeader } from '@/components/SiteHeader';

export const dynamic = 'force-dynamic';

export default async function TopicsPage() {
  const topics = await getTopics();
  return <main><SiteHeader active="topics" />
    <section className="page-intro"><p className="kicker">COLLECTIONS</p><h1>专题</h1><p>把散落的文章编成可以循序阅读的路径。</p></section>
    <section className="topic-list">{topics.map((topic, index) => <Link className="topic-row" href={`/search?topic=` + encodeURIComponent(topic.slug)} key={topic.slug}><span className="topic-index">{String(index + 1).padStart(2, '0')}</span><div><h2>{topic.name}</h2><p>{topic.description || '这个专题正在继续生长。'}</p></div><span className="topic-count">{topic.count} 篇</span><span className="topic-go">↗</span></Link>)}</section>
    <SiteFooter />
  </main>;
}
