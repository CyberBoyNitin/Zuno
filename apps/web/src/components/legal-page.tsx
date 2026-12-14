import Link from "next/link";
import type { ReactNode } from "react";
import { SiteFooter } from "@/components/site-footer";

type LegalPageProps = {
  eyebrow: string;
  title: string;
  children: ReactNode;
};

export function LegalPage({ eyebrow, title, children }: LegalPageProps) {
  return (
    <div className="min-h-screen bg-paper font-display text-ink-1">
      <header className="border-b border-line-1 bg-paper/90 backdrop-blur">
        <div className="mx-auto flex min-h-[56px] max-w-3xl items-center justify-between px-4 sm:px-6">
          <Link href="/" className="flex items-center gap-2" aria-label="Zuno home">
            <span className="flex h-7 w-7 items-center justify-center rounded-md bg-accent font-mono text-sm font-bold text-accent-ink">
              Z
            </span>
            <span className="text-sm font-semibold tracking-tight">Zuno</span>
          </Link>
          <div className="flex items-center gap-4 font-mono text-[11px] uppercase tracking-[0.12em] text-ink-3">
            <Link href="/docs" className="transition-colors hover:text-ink-1">
              Docs
            </Link>
            <Link href="/signup" className="transition-colors hover:text-ink-1">
              Create account
            </Link>
          </div>
        </div>
      </header>

      <main className="mx-auto max-w-3xl px-4 py-14 sm:px-6 sm:py-20">
        <p className="font-mono text-[11px] uppercase tracking-[0.14em] text-ink-3">{eyebrow}</p>
        <h1 className="mt-3 text-balance text-3xl font-semibold leading-tight tracking-tighter text-ink-1 sm:text-4xl">
          {title}
        </h1>
        <p className="mt-3 font-mono text-[11px] text-ink-3">Last updated: December 14, 2026</p>

        <div className="mt-9 space-y-4 text-[14px] leading-6 text-ink-2 [&_a]:text-ink-1 [&_a]:underline [&_a]:decoration-line-2 [&_a]:underline-offset-2 [&_h2]:mt-9 [&_h2]:font-display [&_h2]:text-lg [&_h2]:font-semibold [&_h2]:tracking-tight [&_h2]:text-ink-1 [&_li]:mt-1 [&_strong]:text-ink-1 [&_ul]:list-disc [&_ul]:space-y-1 [&_ul]:pl-5">
          {children}
        </div>
      </main>

      <SiteFooter />
    </div>
  );
}
