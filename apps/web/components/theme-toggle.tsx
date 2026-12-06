"use client";

import { useTheme } from "next-themes";
import { useSyncExternalStore } from "react";

import { cn } from "@/lib/cn";

const emptySubscribe = () => () => {};

function useMounted() {
  return useSyncExternalStore(
    emptySubscribe,
    () => true,
    () => false,
  );
}

const THEMES = ["light", "dark", "system"] as const;

type Theme = (typeof THEMES)[number];

const LABELS: Record<Theme, string> = {
  light: "Terang",
  dark: "Gelap",
  system: "Sistem",
};

export function ThemeToggle({ className }: { className?: string }) {
  const { theme, setTheme } = useTheme();
  const mounted = useMounted();

  const current: Theme =
    mounted && THEMES.includes(theme as Theme) ? (theme as Theme) : "system";

  function cycleTheme() {
    const next = THEMES[(THEMES.indexOf(current) + 1) % THEMES.length];
    setTheme(next);
  }

  return (
    <button
      type="button"
      onClick={cycleTheme}
      aria-label={
        mounted ? `Ganti tema, saat ini ${LABELS[current]}` : "Ganti tema"
      }
      className={cn(
        "inline-flex h-10 items-center justify-center rounded-full border border-border-strong bg-background px-4 text-sm font-semibold text-foreground transition-colors hover:bg-muted",
        className,
      )}
    >
      {mounted ? `Tema: ${LABELS[current]}` : "Tema"}
    </button>
  );
}
