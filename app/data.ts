export type Post = {
  slug: string;
  title: string;
  summary: string;
  date: string;
  readingTime: string;
  topic: string;
  tags: string[];
};

export const posts: Post[] = [
  { slug: 'building-understanding', title: '把复杂系统，写成可以理解的故事', summary: '关于后端工程、工具创造和漫长生活的个人记录。', date: '2026-09-01', readingTime: '8 分钟', topic: '工程手记', tags: ['Golang', '系统设计', '随笔'] },
  { slug: 'postgres-query-review', title: '一次 PostgreSQL 查询优化的完整复盘', summary: '从 1.8 秒到 34 毫秒：执行计划、索引选择与几个错误直觉。', date: '2026-08-28', readingTime: '12 分钟', topic: '工程手记', tags: ['PostgreSQL', '性能'] },
  { slug: 'python-toolbox', title: '我如何整理一套趁手的 Python 工具箱', summary: '脚本、自动化与小工具，不必成为另一个需要维护的大项目。', date: '2026-08-16', readingTime: '6 分钟', topic: '工具箱', tags: ['Python', '效率'] },
  { slug: 'two-days-in-mountains', title: '离开屏幕以后，去山里走两天', summary: '一些照片、声音和关于注意力的短句。', date: '2026-07-30', readingTime: '5 分钟', topic: '生活切片', tags: ['生活', '徒步'] },
];

export const topics = [
  { name: '工程手记', slug: 'engineering', count: 18, description: '系统设计、性能、数据库，以及那些只在生产环境里出现的问题。' },
  { name: '工具箱', slug: 'toolbox', count: 13, description: 'Golang、Python 与我愿意长期保留的工作方法。' },
  { name: '生活切片', slug: 'life', count: 11, description: '离开屏幕后，旅行、声音、阅读与一些慢下来的时刻。' },
];
