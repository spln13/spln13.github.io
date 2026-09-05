import exam from '@/content/legacy-posts/2023-04-03-blog-1.md?raw';
import ashl from '@/content/legacy-posts/2023-10-06-blog-2.md?raw';
import lottery from '@/content/legacy-posts/2023-10-07-blog-3.md?raw';
import golangQueue from '@/content/legacy-posts/2023-10-08-blog-4.md?raw';
import bose from '@/content/legacy-posts/2023-10-15-blog-5.md?raw';
import pruning from '@/content/legacy-posts/2023-10-23-blog-6.md?raw';
import hermes from '@/content/legacy-posts/2023-10-24-blog-7.md?raw';
import knowledgeTransfer from '@/content/legacy-posts/2023-11-11-blog-8.md?raw';
import latex from '@/content/legacy-posts/2023-12-22-blog-9.md?raw';

export const legacyMarkdown: Record<string, string> = {
  'postgraduate-exam-408': exam,
  'ashl-paper-reading': ashl,
  'lottery-ticket-hypothesis': lottery,
  'golang-priority-queue': golangQueue,
  'bose-paper-reading': bose,
  'rethinking-network-pruning': pruning,
  'hermes-paper-reading': hermes,
  'personalized-federated-learning': knowledgeTransfer,
  'generate-pdf-with-latex': latex,
};
