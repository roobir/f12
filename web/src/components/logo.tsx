// The badge of F12: a shield with six sides. assets/f12.svg is the same without details, for the browser tab.
import { useId } from "react";
import { cn } from "@/lib/utils";

export function Logo({ className }: { className?: string }) {
  const edge = useId();
  return (
    <svg viewBox="0 0 48 48" role="img" aria-label="F12" className={cn("size-10 flex-none", className)}>
      <linearGradient id={edge} x1="0" y1="0" x2="1" y2="1">
        <stop offset="0" stopColor="#06b6d4" />
        <stop offset="1" stopColor="#10b981" />
      </linearGradient>
      <path
        d="M24 2.500 43 13.200v21.600L24 45.500 5 34.800V13.200z"
        fill="#0d1526"
        stroke={`url(#${edge})`}
        strokeWidth="2.600"
        strokeLinejoin="round"
      />
      <g fill="none" stroke="#10b981" strokeWidth="1.200" opacity=".9">
        <path d="M24 4v4.500M16.500 14.500l-3-2.600M31.500 14.500l3-2.600M24 44v-4.500M16.500 33.500l-3 2.600M31.500 33.500l3 2.600" />
        <circle cx="24" cy="10.200" r="1.700" />
        <circle cx="24" cy="37.800" r="1.700" />
      </g>
      <path
        d="M10.500 30.500v-13h8M10.500 23.800h6.800M21.500 20.200l3.500-2.700v13M30.300 20.300c.9-3.900 7-3.900 7-.1 0 2.700-7 5.800-7 9h7.800"
        fill="none"
        stroke="#e2e8f0"
        strokeWidth="2.800"
        strokeLinejoin="round"
      />
    </svg>
  );
}
