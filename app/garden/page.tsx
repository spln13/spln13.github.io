import { getGraph } from '@/lib/api';
import { KnowledgeGraph } from '@/components/KnowledgeGraph';
import { SiteHeader } from '@/components/SiteHeader';
import { SiteFooter } from '@/components/SiteFooter';

export const dynamic = 'force-dynamic';

export default async function GardenPage() {
  const graph = await getGraph();
  return <main><SiteHeader active="garden" /><section className="page-intro graph-intro"><p className="kicker">CONNECTED NOTES</p><h1>知识图谱</h1><p>文章连接标签与专题。悬停一个节点，看看它与哪些想法相连；点击即可继续阅读。</p></section><section className="garden"><div className="graph-legend"><span><i className="post" />文章</span><span><i className="tag" />标签</span><span><i className="topic" />专题</span></div><KnowledgeGraph graph={graph} /></section><SiteFooter /></main>;
}
