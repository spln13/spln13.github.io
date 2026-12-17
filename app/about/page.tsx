import { SiteFooter } from '@/components/SiteFooter';
import { SiteHeader } from '@/components/SiteHeader';
import { getSettings } from '@/lib/api';

export const dynamic = 'force-dynamic';

export default async function AboutPage() {
  const settings = await getSettings();
  return (
    <main><SiteHeader active="about" />
      <section className="profile-hero">
        <div className="profile-photo"><img src="/images/nan-li.jpg" alt="Nan Li 肖像" /></div>
        <div className="profile-title"><p className="kicker">ABOUT {settings.authorName.toUpperCase()}</p><h1>后端工程、推荐系统，<br />以及持续生长的好奇心。</h1><p>{settings.authorBio}</p>{settings.githubUrl && <a className="text-action" href={settings.githubUrl}>GitHub @spln13 <span>↗</span></a>}</div>
      </section>
      <section className="profile-sections">
        <div className="profile-section"><p className="profile-label">EDUCATION</p><div className="profile-timeline"><article><span>2023 — 2026</span><h2>华东师范大学</h2><p>软件工程 · 硕士</p></article><article><span>2019 — 2023</span><h2>北京化工大学</h2><p>计算机科学与技术 · 本科</p></article></div></div>
        <div className="profile-section"><p className="profile-label">EXPERIENCE</p><div className="profile-timeline"><article><span>2025</span><h2>ByteDance</h2><p>参与抖音社交与创作工具推荐系统的架构设计和优化，并获得转正 Offer。</p></article><article><span>2024 — 2025</span><h2>TikTok</h2><p>负责 TikTok 本地生活业务的后端开发。</p></article><article><span>2024</span><h2>哔哩哔哩</h2><p>参与面向监管的数据报送系统开发与维护。</p></article></div></div>
        <div className="profile-section profile-personal"><p className="profile-label">OFF THE CLOCK</p><div><h2>球场、音乐、韩语和书。</h2><p>喜欢健身、篮球与跑步，是 TWICE 的听众，也在学习韩语。空闲时会看剧、玩游戏，并阅读文学、政治与哲学。</p><img src="/images/nan-sunset.jpg" alt="Nan Li 在夕阳下的生活照片" /></div></div>
      </section>
      <aside className="about-facts profile-facts"><div><strong>9</strong><span>篇旧站文章</span></div><div><strong>3</strong><span>内容专题</span></div><div><strong>Go</strong><span>主要语言</span></div></aside>
      <SiteFooter />
    </main>
  );
}
