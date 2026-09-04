import type { Metadata } from 'next';
import './globals.css';

export const metadata: Metadata = {
  metadataBase: new URL('https://pangzhi-side-notes.sweet-ape-3466.chatgpt.site'),
  title: '旁枝 · Side Notes',
  description: '一名后端工程师关于 Golang、Python、系统设计与生活的个人数字花园。',
  openGraph: {
    title: '旁枝 · Side Notes',
    description: '沿着问题生长，记录每一条旁枝。',
    images: [],
  },
  twitter: {
    card: 'summary_large_image',
    title: '旁枝 · Side Notes',
    description: '沿着问题生长，记录每一条旁枝。',
    images: [],
  },
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="zh-CN">
      <body>{children}</body>
    </html>
  );
}
