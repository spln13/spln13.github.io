import type { ReactNode } from 'react';

function stripFrontmatter(markdown: string) {
  return markdown.replace(/^---\r?\n[\s\S]*?\r?\n---\r?\n/, '').trim();
}

function safeHref(value: string) {
  if (value.startsWith('/') || value.startsWith('#') || /^https?:\/\//i.test(value)) return value;
  return '#';
}

function inline(text: string): ReactNode[] {
  const parts: ReactNode[] = [];
  const expression = /(\[[^\]]+\]\([^)]+\)|\*\*[^*]+\*\*|`[^`]+`|==[^=]+==)/g;
  let cursor = 0;
  let match: RegExpExecArray | null;
  while ((match = expression.exec(text))) {
    if (match.index > cursor) parts.push(text.slice(cursor, match.index));
    const token = match[0];
    if (token.startsWith('[')) {
      const parsed = token.match(/^\[([^\]]+)\]\(([^)]+)\)$/);
      if (parsed) parts.push(<a href={safeHref(parsed[2])} key={`${match.index}-${token}`}>{parsed[1]}</a>);
    } else if (token.startsWith('**')) {
      parts.push(<strong key={`${match.index}-${token}`}>{token.slice(2, -2)}</strong>);
    } else if (token.startsWith('`')) {
      parts.push(<code key={`${match.index}-${token}`}>{token.slice(1, -1)}</code>);
    } else {
      parts.push(<mark key={`${match.index}-${token}`}>{token.slice(2, -2)}</mark>);
    }
    cursor = match.index + token.length;
  }
  if (cursor < text.length) parts.push(text.slice(cursor));
  return parts;
}

export function MarkdownArticle({ markdown }: { markdown: string }) {
  const lines = stripFrontmatter(markdown).split(/\r?\n/);
  const nodes: ReactNode[] = [];
  let paragraph: string[] = [];
  let code: string[] | null = null;
  let codeLanguage = '';
  let list: { ordered: boolean; items: string[] } | null = null;

  const flushParagraph = () => {
    if (!paragraph.length) return;
    nodes.push(<p key={`p-${nodes.length}`}>{inline(paragraph.join(' '))}</p>);
    paragraph = [];
  };
  const flushList = () => {
    if (!list) return;
    const Tag = list.ordered ? 'ol' : 'ul';
    nodes.push(<Tag key={`list-${nodes.length}`}>{list.items.map((item, index) => <li key={index}>{inline(item)}</li>)}</Tag>);
    list = null;
  };

  for (const line of lines) {
    const fence = line.match(/^```(.*)$/);
    if (fence) {
      flushParagraph(); flushList();
      if (code) {
        nodes.push(<pre key={`code-${nodes.length}`} data-language={codeLanguage}><code>{code.join('\n')}</code></pre>);
        code = null; codeLanguage = '';
      } else {
        code = []; codeLanguage = fence[1].trim();
      }
      continue;
    }
    if (code) { code.push(line); continue; }
    if (!line.trim()) { flushParagraph(); flushList(); continue; }

    const image = line.trim().match(/^!\[([^\]]*)\]\(([^)]+)\)$/);
    if (image) {
      flushParagraph(); flushList();
      nodes.push(<figure key={`image-${nodes.length}`}><img src={safeHref(decodeURI(image[2]))} alt={image[1]} loading="lazy" /><figcaption>{image[1]}</figcaption></figure>);
      continue;
    }
    const heading = line.match(/^(#{1,4})\s+(.+)$/);
    if (heading) {
      flushParagraph(); flushList();
      const level = Math.min(heading[1].length + 1, 4);
      if (level === 2) nodes.push(<h2 key={`h-${nodes.length}`}>{inline(heading[2])}</h2>);
      else if (level === 3) nodes.push(<h3 key={`h-${nodes.length}`}>{inline(heading[2])}</h3>);
      else nodes.push(<h4 key={`h-${nodes.length}`}>{inline(heading[2])}</h4>);
      continue;
    }
    const item = line.match(/^\s*(?:(\d+)\.|[-*])\s+(.+)$/);
    if (item) {
      flushParagraph();
      const ordered = Boolean(item[1]);
      if (!list || list.ordered !== ordered) { flushList(); list = { ordered, items: [] }; }
      list.items.push(item[2]);
      continue;
    }
    if (/^[-_]{3,}$/.test(line.trim())) { flushParagraph(); flushList(); nodes.push(<hr key={`hr-${nodes.length}`} />); continue; }
    if (line.startsWith('>')) { flushParagraph(); flushList(); nodes.push(<blockquote key={`quote-${nodes.length}`}>{inline(line.replace(/^>\s?/, ''))}</blockquote>); continue; }
    paragraph.push(line.trim());
  }
  flushParagraph(); flushList();
  if (code) nodes.push(<pre key={`code-${nodes.length}`}><code>{code.join('\n')}</code></pre>);
  return <div className="article-body markdown-body">{nodes}</div>;
}
