import { SiteFooter } from '@/components/SiteFooter';
import { SiteHeader } from '@/components/SiteHeader';
import { topics } from '@/app/data';

export default function TopicsPage() {
  return (
    <main><SiteHeader active="topics" />
      <section className="page-intro"><p className="kicker">COLLECTIONS</p><h1>专题</h1><p>把散落的文章编成可以循序阅读的路径。</p></section>
      <section className="topic-list">
        {topics.map((topic, index) => <a className="topic-row" href={`/search?topic=${encodeURIComponent(topic.name)}`} key={topic.slug}><span className="topic-index">0{index + 1}</span><div><h2>{topic.name}</h2><p>{topic.description}</p></div><span className="topic-count">{topic.count} 篇</span><span className="topic-go">↗</span></a>)}
      </section><SiteFooter />
    </main>
  );
}
