import type { Metadata } from 'next';
import './globals.css';

export const metadata: Metadata = {
  metadataBase: new URL('https://pangzhi-side-notes.sweet-ape-3466.chatgpt.site'),
  title: '旁枝 · Side Notes',
  description: 'Nan Li 关于 Golang、推荐系统、机器学习论文与个人成长的数字花园。',
  openGraph: {
    title: '旁枝 · Side Notes',
    description: 'Nan Li 关于 Golang、推荐系统、机器学习论文与个人成长的数字花园。',
    images: [],
  },
  twitter: {
    card: 'summary_large_image',
    title: '旁枝 · Side Notes',
    description: 'Nan Li 关于 Golang、推荐系统、机器学习论文与个人成长的数字花园。',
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
