import * as React from "react"
import type { LucideIcon } from "lucide-react"

export function EmptyState({
  icon: Icon,
  title,
  description,
  action,
}: {
  icon?: LucideIcon
  title: string
  description?: string
  action?: React.ReactNode
}) {
  return (
    <div className="flex flex-col items-center justify-center gap-3 px-6 py-12 text-center">
      {Icon ? (
        <Icon
          aria-hidden="true"
          className="size-10 text-foreground-muted"
          strokeWidth={1.5}
        />
      ) : null}
      <div className="flex flex-col gap-1">
        <p className="text-[17px] font-bold text-foreground">{title}</p>
        {description ? (
          <p className="max-w-sm text-sm text-foreground-muted">{description}</p>
        ) : null}
      </div>
      {action ? <div className="mt-2">{action}</div> : null}
    </div>
  )
}
