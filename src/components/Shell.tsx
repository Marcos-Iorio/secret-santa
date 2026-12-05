import type { ReactNode } from "react";

const FLAKES = [
  [4, 8, 11, 0], [11, 5, 15, 3], [19, 10, 13, 6], [27, 6, 17, 1], [35, 7, 12, 8], [44, 5, 16, 4],
  [52, 9, 14, 9], [61, 6, 18, 2], [69, 8, 12, 7], [77, 5, 15, 5], [85, 10, 13, 0], [93, 6, 17, 10],
];

export function Tree({ size = 40 }: { size?: number }) {
  return (
    <svg width={size} height={size} viewBox="0 0 40 40" fill="none" aria-hidden="true">
      <path d="M20 4 L31 18 H26 L34 29 H6 L14 18 H9 Z" fill="#2E7D55" stroke="#C9A24B" strokeWidth="1.5" strokeLinejoin="round" />
      <rect x="17" y="29" width="6" height="7" fill="#8a5a3b" />
      <circle cx="20" cy="4" r="2.4" fill="#C9A24B" />
      <circle cx="16" cy="22" r="1.6" fill="#E04A52" />
      <circle cx="24" cy="24" r="1.6" fill="#C9A24B" />
    </svg>
  );
}

export function Gift({ size = 28 }: { size?: number }) {
  return (
    <svg width={size} height={size} viewBox="0 0 28 28" fill="none" aria-hidden="true">
      <rect x="3" y="11" width="22" height="14" rx="2" fill="#B3262E" />
      <rect x="2" y="7" width="24" height="6" rx="2" fill="#8f1d24" />
      <rect x="12.5" y="7" width="3" height="18" fill="#C9A24B" />
      <path d="M14 7 C10 1 5 4 9 7 Z M14 7 C18 1 23 4 19 7 Z" fill="#C9A24B" />
    </svg>
  );
}

export function Shell({ children, right }: { children: ReactNode; right?: ReactNode }) {
  return (
    <div className="shell">
      {FLAKES.map(([left, size, dur, delay], i) => (
        <div
          key={i}
          className="flake"
          style={{ left: `${left}%`, width: size, height: size, animationDuration: `${dur}s`, animationDelay: `${delay}s` }}
        />
      ))}
      <div className="wrap">
        <header className="top">
          <div className="brand">
            <Tree />
            <span>Amigo Invisible</span>
          </div>
          {right}
        </header>
        {children}
      </div>
    </div>
  );
}
