import { SiteFooter } from '@/components/SiteFooter';
import { SiteHeader } from '@/components/SiteHeader';

export default function AboutPage() {
  return (
    <main><SiteHeader active="about" />
      <section className="about-page">
        <div><p className="kicker">ABOUT ME</p><h1>写代码，也记录<br />代码之外的生活。</h1></div>
        <div className="about-copy"><p className="about-lead">你好，我是一名后端工程师。</p><p>我主要使用 Golang 和 Python，喜欢把复杂问题拆成朴素、可靠的系统。这个网站是我的长期数字花园：技术文章会持续修订，生活记录则尽量保留它发生时的样子。</p><p>如果你也在研究数据库、分布式系统、开发工具，或者只是想聊聊一本好书，欢迎来信。</p><a className="primary-action" href="mailto:hello@example.com">给我写信 <span>↗</span></a></div>
        <aside className="about-facts"><div><strong>42</strong><span>文章</span></div><div><strong>3</strong><span>专题</span></div><div><strong>∞</strong><span>好奇心</span></div></aside>
      </section><SiteFooter />
    </main>
  );
}
