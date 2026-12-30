// Small helpers without a better home.
import { type ClassValue, clsx } from "clsx";
import { twMerge } from "tailwind-merge";

/** Joins class names; later Tailwind classes win over earlier ones. */
export const cn = (...inputs: ClassValue[]): string => twMerge(clsx(inputs));

export const when = (seconds: number): string =>
  new Date(seconds * 1000).toLocaleString(undefined, { dateStyle: "medium", timeStyle: "short" });

export const daysUntil = (seconds: number): number => Math.floor((seconds * 1000 - Date.now()) / 86_400_000);

export const count = (n: number, one: string, many = `${one}s`): string => `${n} ${n === 1 ? one : many}`;

/** A rate, with a decimal while it is small. */
export const perSecond = (n: number): string => n.toFixed(n < 10 ? 1 : 0);

const units = ["B", "KB", "MB", "GB", "TB", "PB"];

/** A size that people can read. */
export function bytes(n: number): string {
  const step = n > 0 ? Math.min(units.length - 1, Math.floor(Math.log2(n) / 10)) : 0;
  const value = n / 1024 ** step;
  return `${value.toFixed(value < 10 && step > 0 ? 1 : 0)} ${units[step]}`;
}
