function embedURL(raw: string) {
  try {
    const url = new URL(raw);
    if (url.hostname === 'open.spotify.com') {
      if (!url.pathname.startsWith('/embed/')) url.pathname = '/embed' + url.pathname;
      return url.toString();
    }
    if (url.hostname === 'music.apple.com' || url.hostname.endsWith('.music.apple.com')) {
      url.hostname = 'embed.music.apple.com';
      return url.toString();
    }
    if (url.hostname === 'music.163.com') return url.toString();
  } catch {}
  return '';
}

export function MusicCard({ type, url, title }: { type?: string; url?: string; title?: string }) {
  if (!type || !url) return null;
  const embed = type === 'embed' ? embedURL(url) : '';
  return <aside className="music-card">
    <div className="music-note" aria-hidden="true">♫</div>
    <div><span>READING SOUNDTRACK</span><strong>{title || '这篇文章的背景音乐'}</strong></div>
    {embed ? <iframe title={title || '文章背景音乐'} src={embed} loading="lazy" allow="autoplay; encrypted-media; fullscreen; picture-in-picture" /> :
      <audio controls preload="none" src={url}>你的浏览器不支持音频播放。</audio>}
  </aside>;
}
