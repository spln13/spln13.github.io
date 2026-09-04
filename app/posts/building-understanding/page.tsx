import type { Metadata } from 'next';
import { SiteFooter } from '@/components/SiteFooter';
import { SiteHeader } from '@/components/SiteHeader';

export const metadata: Metadata = {
  title: '把复杂系统，写成可以理解的故事 · 旁枝',
  description: '关于理解复杂系统、写作与工程判断的一篇手记。',
  openGraph: { title: '把复杂系统，写成可以理解的故事', description: '关于理解复杂系统、写作与工程判断的一篇手记。', images: [] },
  twitter: { card: 'summary', title: '把复杂系统，写成可以理解的故事', description: '关于理解复杂系统、写作与工程判断的一篇手记。', images: [] },
};

export default function ArticlePage() {
  return (
    <main><SiteHeader active="posts" />
      <article className="article-page">
        <header className="article-head"><p className="kicker">工程手记 · 2026.09.01</p><h1>把复杂系统，写成<br />可以理解的故事</h1><p>复杂不是深刻。真正困难的，是找到一种结构，让另一个人能够沿着你的判断重新走一遍。</p><div className="article-tags"><a href="/search?q=Golang">#Golang</a><a href="/search?q=系统设计">#系统设计</a><span>8 分钟阅读</span></div></header>
        <div className="audio-card"><button type="button" aria-label="播放本文配乐">▶</button><div><span>本文配乐</span><strong>Quietly Building · Online source</strong></div><audio controls preload="none" src="https://www.soundhelix.com/examples/mp3/SoundHelix-Song-1.mp3">你的浏览器不支持音频播放。</audio></div>
        <div className="article-body">
          <p className="article-dropcap">第一次面对一个陌生系统时，我们看到的通常不是“设计”，而是一堆事实：服务、表、队列、超时、历史兼容和几条不能碰的红线。</p>
          <h2>先找到系统真正保护的东西</h2><p>阅读代码之前，我更愿意先问三个问题：它为谁服务？最不能接受的失败是什么？在压力最大的时候，系统选择牺牲什么？这些问题决定了架构图里哪些箭头才真正重要。</p>
          <blockquote>好的技术文章不是展示答案，而是保留抵达答案的路径。</blockquote>
          <h2>把判断写进结构里</h2><p>一篇工程复盘应该把背景、约束、候选方案、选择和结果分开。读者不一定认同结论，但应该能够检查推理。代码片段只在它能够解释边界时出现，而不是用来证明作者写过代码。</p>
          <pre><code>{`type Decision struct {\n    Context     string\n    Constraints []string\n    Choice      string\n    Tradeoffs   []string\n}`}</code></pre>
          <h2>持续修订，而不是假装完成</h2><p>系统会变化，理解也会变化。因此这里的技术文章会标记更新时间，重要结论改变时保留修订说明。写作不只是输出，它也是一种慢速的测试。</p>
        </div>
      </article><SiteFooter />
    </main>
  );
}
