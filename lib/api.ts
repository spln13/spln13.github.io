import { posts as legacyPosts, topics as legacyTopics } from '@/app/data';
import { legacyMarkdown } from '@/app/legacy-content';

export type PostRecord = {
  id?: number; slug: string; title: string; summary: string; html?: string; markdown?: string;
  coverUrl?: string; bgmType?: 'upload' | 'external' | 'embed' | ''; bgmUrl?: string; bgmTitle?: string;
  status?: string; publishedAt?: string; scheduledAt?: string; createdAt?: string; updatedAt?: string;
  tags: string[]; topics: string[]; readingTime?: string;
};
export type TaxonomyItem = { id?: number; slug: string; name: string; description?: string; count: number };
export type GraphData = { nodes: { id: string; label: string; kind: 'post'|'tag'|'topic'; slug: string }[]; edges: { source: string; target: string; kind: string }[] };
export type TimelineItem = { slug: string; title: string; summary: string; date: string; topics: string[] };
export type SiteSettings = { siteTitle: string; siteDescription: string; authorName: string; authorBio: string; authorLocation: string; githubUrl: string };

const base = process.env.API_INTERNAL_URL?.replace(/\/$/, '');
async function api<T>(path: string): Promise<T | null> {
  if (!base) return null;
  try {
    const response = await fetch(base + path, { cache: 'no-store' });
    if (!response.ok) return null;
    return await response.json() as T;
  } catch { return null; }
}

function legacyRecord(item: (typeof legacyPosts)[number]): PostRecord {
  return { ...item, topics: [item.topic], tags: item.tags, markdown: legacyMarkdown[item.slug], publishedAt: item.date, status: 'published' };
}

export async function listPosts(params: { q?: string; tag?: string; topic?: string; limit?: number } = {}) {
  const query = new URLSearchParams();
  Object.entries(params).forEach(([key, value]) => { if (value !== undefined && value !== '') query.set(key, String(value)); });
  const result = await api<{ items: PostRecord[] }>(`/api/posts?` + query);
  if (result) return result.items;
  const term = params.q?.toLowerCase();
  const legacyTopicName = legacyTopics.find((topic) => topic.slug === params.topic)?.name || params.topic;
  return legacyPosts.map(legacyRecord).filter((post) => {
    const text = [post.title, post.summary, ...post.tags, ...post.topics, post.markdown].join(' ').toLowerCase();
    return (!term || text.includes(term)) && (!params.tag || post.tags.some((tag) => tag.toLowerCase().replaceAll(' ', '-') === params.tag)) && (!params.topic || post.topics.includes(legacyTopicName || ''));
  }).slice(0, params.limit || 100);
}

export async function getPost(slug: string) {
  const result = await api<PostRecord>(`/api/posts/` + encodeURIComponent(slug));
  return result || (legacyPosts.find((post) => post.slug === slug) ? legacyRecord(legacyPosts.find((post) => post.slug === slug)!) : null);
}

export async function getTopics() {
  const result = await api<{ items: TaxonomyItem[] }>('/api/topics');
  return result?.items || legacyTopics;
}

export async function getTags() {
  const result = await api<{ items: TaxonomyItem[] }>('/api/tags');
  if (result) return result.items;
  const counts = new Map<string, number>();
  legacyPosts.forEach((post) => post.tags.forEach((tag) => counts.set(tag, (counts.get(tag) || 0) + 1)));
  return [...counts].map(([name, count]) => ({ name, slug: name.toLowerCase().replaceAll(' ', '-'), count }));
}

export async function getGraph(): Promise<GraphData> {
  const result = await api<GraphData>('/api/graph');
  if (result) return result;
  const nodes: GraphData['nodes'] = [];
  const edges: GraphData['edges'] = [];
  const seen = new Set<string>();
  legacyPosts.forEach((post, index) => {
    const postId = `post:` + index; nodes.push({ id: postId, label: post.title, kind: 'post', slug: post.slug });
    post.tags.forEach((tag) => { const id = `tag:` + tag; if (!seen.has(id)) { seen.add(id); nodes.push({ id, label: tag, kind: 'tag', slug: tag.toLowerCase().replaceAll(' ', '-') }); } edges.push({ source: postId, target: id, kind: 'tagged' }); });
    const topicId = `topic:` + post.topic; if (!seen.has(topicId)) { seen.add(topicId); nodes.push({ id: topicId, label: post.topic, kind: 'topic', slug: post.topic }); } edges.push({ source: postId, target: topicId, kind: 'collected' });
  });
  return { nodes, edges };
}

export async function getTimeline(): Promise<TimelineItem[]> {
  const result = await api<{ items: TimelineItem[] }>('/api/timeline');
  return result?.items || legacyPosts.map((post) => ({ slug: post.slug, title: post.title, summary: post.summary, date: post.date, topics: [post.topic] }));
}

export async function getSettings(): Promise<SiteSettings> {
  return await api<SiteSettings>('/api/settings') || { siteTitle: '旁枝 · Side Notes', siteDescription: '关于 Golang、推荐系统、机器学习论文与个人成长的数字花园。', authorName: 'Nan Li', authorBio: '后端工程师，关注推荐系统架构与大、小模型协同。', authorLocation: '上海', githubUrl: 'https://github.com/spln13' };
}
