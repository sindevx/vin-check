interface Props {
  value: number; // 0.0 – 1.0
  size?: 'sm' | 'md';
}

export function ConfidenceBadge({ value, size = 'sm' }: Props) {
  const pct = Math.round(value * 100);
  const color =
    pct >= 80
      ? 'bg-emerald-100 text-emerald-700'
      : pct >= 50
        ? 'bg-amber-100 text-amber-700'
        : 'bg-red-100 text-red-600';

  return (
    <span
      className={`inline-flex items-center rounded-full font-mono font-medium ${color} ${
        size === 'sm' ? 'text-xs px-2 py-0.5' : 'text-sm px-2.5 py-1'
      }`}
    >
      {pct}%
    </span>
  );
}
