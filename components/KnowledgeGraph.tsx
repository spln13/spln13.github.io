'use client';

import Link from 'next/link';
import { useMemo, useState } from 'react';
import type { GraphData } from '@/lib/api';

export function KnowledgeGraph({ graph }: { graph: GraphData }) {
  const [selected, setSelected] = useState<string | null>(null);
  const positions = useMemo(() => graph.nodes.map((node, index) => {
    const angle = (index / Math.max(graph.nodes.length, 1)) * Math.PI * 2;
    const ring = node.kind === 'post' ? 38 : node.kind === 'topic' ? 20 : 46;
    return { ...node, x: 50 + Math.cos(angle * 1.7) * ring, y: 50 + Math.sin(angle) * ring };
  }), [graph.nodes]);
  const position = new Map(positions.map((node) => [node.id, node]));
  const connected = new Set(selected ? graph.edges.flatMap((edge) => edge.source === selected ? [edge.target] : edge.target === selected ? [edge.source] : []) : []);
  return <div className="graph-shell">
    <svg className="graph-lines" viewBox="0 0 100 100" aria-hidden="true">{graph.edges.map((edge, index) => {
      const from = position.get(edge.source); const to = position.get(edge.target); if (!from || !to) return null;
      const active = !selected || edge.source === selected || edge.target === selected;
      return <line key={index} x1={from.x} y1={from.y} x2={to.x} y2={to.y} className={active ? 'active' : ''} />;
    })}</svg>
    {positions.map((node) => {
      const active = !selected || node.id === selected || connected.has(node.id);
      const href = node.kind === 'post' ? `/posts/` + node.slug : node.kind === 'tag' ? `/search?tag=` + encodeURIComponent(node.slug) : `/search?topic=` + encodeURIComponent(node.slug);
      return <Link href={href} onMouseEnter={() => setSelected(node.id)} onMouseLeave={() => setSelected(null)} onFocus={() => setSelected(node.id)} onBlur={() => setSelected(null)} key={node.id} className={`graph-node ` + node.kind + (active ? ' active' : '')} style={{ left: node.x + '%', top: node.y + '%' }}>{node.label}</Link>;
    })}
  </div>;
}
