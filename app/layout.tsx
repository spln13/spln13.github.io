import type { Metadata } from 'next';
import './globals.css';

const publicURL = process.env.PUBLIC_BASE_URL || 'http://localhost:3000';

export const metadata: Metadata = {
  metadataBase: new URL(publicURL),
  title: '旁枝 · Side Notes',
  description: 'Nan Li 关于 Golang、推荐系统、机器学习论文与个人成长的数字花园。',
  openGraph: {
    title: '旁枝 · Side Notes',
    description: 'Nan Li 关于 Golang、推荐系统、机器学习论文与个人成长的数字花园。',
    images: [{ url: '/og.png', width: 1200, height: 630, alt: '旁枝 · Side Notes' }],
  },
  twitter: {
    card: 'summary_large_image',
    title: '旁枝 · Side Notes',
    description: 'Nan Li 关于 Golang、推荐系统、机器学习论文与个人成长的数字花园。',
    images: ['/og.png'],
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
