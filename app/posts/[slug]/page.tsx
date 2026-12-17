import type { Metadata } from 'next';
import Link from 'next/link';
import { notFound } from 'next/navigation';
import { getPost } from '@/lib/api';
import { MarkdownArticle } from '@/components/MarkdownArticle';
import { MusicCard } from '@/components/MusicCard';
import { SiteFooter } from '@/components/SiteFooter';
import { SiteHeader } from '@/components/SiteHeader';

export const dynamic = 'force-dynamic';

export async function generateMetadata({ params }: { params: Promise<{ slug: string }> }): Promise<Metadata> {
  const { slug } = await params; const post = await getPost(slug); if (!post) return {};
  return { title: post.title + ' · 旁枝', description: post.summary, openGraph: { title: post.title, description: post.summary, images: post.coverUrl ? [post.coverUrl] : [] }, twitter: { card: post.coverUrl ? 'summary_large_image' : 'summary', title: post.title, description: post.summary, images: post.coverUrl ? [post.coverUrl] : [] } };
}
export default async function PostPage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params; const post = await getPost(slug); if (!post) notFound();
  return <main><SiteHeader active="posts" /><article className="article-page">
    <header className="article-head"><p className="kicker">{post.topics[0] || '随笔'} · {(post.publishedAt || post.createdAt || '').slice(0, 10)}</p><h1>{post.title}</h1><p>{post.summary}</p><div className="article-tags">{post.tags.map((tag) => <Link href={`/search?q=` + encodeURIComponent(tag)} key={tag}>#{tag}</Link>)}</div></header>
    <MusicCard type={post.bgmType} url={post.bgmUrl} title={post.bgmTitle} />
    {post.html ? <div className="article-body markdown-body" dangerouslySetInnerHTML={{ __html: post.html }} /> : <MarkdownArticle markdown={post.markdown || ''} />}
  </article><SiteFooter /></main>;
}
