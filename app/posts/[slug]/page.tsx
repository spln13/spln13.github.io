import type { Metadata } from 'next';
import { notFound } from 'next/navigation';
import { posts } from '@/app/data';
import { legacyMarkdown } from '@/app/legacy-content';
import { MarkdownArticle } from '@/components/MarkdownArticle';
import { SiteFooter } from '@/components/SiteFooter';
import { SiteHeader } from '@/components/SiteHeader';

export function generateStaticParams() {
  return posts.map((post) => ({ slug: post.slug }));
}

export async function generateMetadata({ params }: { params: Promise<{ slug: string }> }): Promise<Metadata> {
  const { slug } = await params;
  const post = posts.find((item) => item.slug === slug);
  if (!post) return {};
  return {
    title: `${post.title} · 旁枝`,
    description: post.summary,
    openGraph: { title: post.title, description: post.summary, images: [] },
    twitter: { card: 'summary', title: post.title, description: post.summary, images: [] },
  };
}

export default async function PostPage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params;
  const post = posts.find((item) => item.slug === slug);
  const markdown = legacyMarkdown[slug];
  if (!post || !markdown) notFound();
  return (
    <main><SiteHeader active="posts" />
      <article className="article-page">
        <header className="article-head"><p className="kicker">{post.topic} · {post.date}</p><h1>{post.title}</h1><p>{post.summary}</p><div className="article-tags">{post.tags.map((tag) => <a href={`/search?q=${encodeURIComponent(tag)}`} key={tag}>#{tag}</a>)}<span>{post.readingTime}</span></div></header>
        <MarkdownArticle markdown={markdown} />
      </article><SiteFooter />
    </main>
  );
}
