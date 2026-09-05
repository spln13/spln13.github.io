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
  { slug: 'generate-pdf-with-latex', title: 'How to Generate PDF using LaTeX', summary: '使用 LaTeX 与 BibTeX 生成包含参考文献的 PDF。', date: '2023-12-22', readingTime: '1 分钟', topic: '工程工具', tags: ['LaTeX', '论文写作'] },
  { slug: 'personalized-federated-learning', title: 'Parameterized Knowledge Transfer for Personalized Federated Learning', summary: '通过可训练的知识系数矩阵，在数据分布相似的客户端之间强化协作。', date: '2023-11-11', readingTime: '2 分钟', topic: '机器学习论文', tags: ['Machine Learning', 'Paper Reading'] },
  { slug: 'hermes-paper-reading', title: 'Hermes Paper Reading Notes', summary: '面向异构移动客户端的高效联邦学习框架与个性化稀疏模型。', date: '2023-10-24', readingTime: '3 分钟', topic: '机器学习论文', tags: ['Machine Learning', 'Federated Learning'] },
  { slug: 'rethinking-network-pruning', title: 'Rethinking the Value of Network Pruning', summary: '重新审视剪枝网络中继承权重、目标架构和随机初始化的价值。', date: '2023-10-23', readingTime: '3 分钟', topic: '机器学习论文', tags: ['Machine Learning', 'Network Pruning'] },
  { slug: 'bose-paper-reading', title: 'BOSE: Block-Wise Federated Learning', summary: '异构边缘设备中的分块训练、设备资源估计与轮次截止时间调整。', date: '2023-10-15', readingTime: '3 分钟', topic: '机器学习论文', tags: ['Machine Learning', 'Federated Learning'] },
  { slug: 'golang-priority-queue', title: 'Golang 优先队列与有序集合的实现', summary: '以股票价格波动问题为例，对比 container/heap 与红黑树两种实现。', date: '2023-10-08', readingTime: '6 分钟', topic: '工程工具', tags: ['Golang', 'LeetCode'] },
  { slug: 'lottery-ticket-hypothesis', title: 'The Lottery Ticket Hypothesis', summary: '关于稀疏、可训练子网络和迭代剪枝的论文阅读笔记。', date: '2023-10-07', readingTime: '4 分钟', topic: '机器学习论文', tags: ['Machine Learning', 'Paper Reading'] },
  { slug: 'ashl-paper-reading', title: 'ASHL: Adaptive Multi-stage Distributed Training', summary: '面向异构环境的自适应多阶段分布式深度学习训练方案。', date: '2023-10-06', readingTime: '7 分钟', topic: '机器学习论文', tags: ['Machine Learning', 'Distributed Training'] },
  { slug: 'postgraduate-exam-408', title: '23 考研 22408 一战 416 分经验分享', summary: '从数学、408、英语、政治到复试的完整备考过程与个人复盘。', date: '2023-04-13', readingTime: '28 分钟', topic: '成长记录', tags: ['考研', '经验分享'] },
];

export const topics = [
  { name: '机器学习论文', slug: 'machine-learning-papers', count: 6, description: '联邦学习、分布式训练、模型剪枝与个性化知识迁移的阅读笔记。' },
  { name: '工程工具', slug: 'engineering-tools', count: 2, description: 'Golang 数据结构、LaTeX，以及能解决具体问题的工程实践。' },
  { name: '成长记录', slug: 'growth', count: 1, description: '关于学习、选择和一段人生阶段的诚实复盘。' },
];
