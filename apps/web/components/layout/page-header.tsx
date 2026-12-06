import Link from "next/link";
import { ArrowLeft } from "lucide-react";
import type { ReactNode } from "react";

import { Button } from "@/components/ui/button";

export function PageHeader({
  title,
  backHref,
  tabs,
}: {
  title: string;
  backHref?: string;
  tabs?: ReactNode;
}) {
  return (
    <header className="sticky top-[52px] z-10 border-b border-border bg-background/90 backdrop-blur md:top-0">
      <div className="flex min-h-[53px] items-center gap-3 px-4">
        {backHref ? (
          <Button
            asChild
            variant="ghost"
            size="icon"
            className="-ml-2 size-11 shrink-0"
          >
            <Link href={backHref} aria-label="Kembali">
              <ArrowLeft aria-hidden="true" className="size-5" />
            </Link>
          </Button>
        ) : null}
        <h1 className="min-w-0 truncate text-xl font-extrabold">{title}</h1>
      </div>
      {tabs ? <div className="px-4">{tabs}</div> : null}
    </header>
  );
}
