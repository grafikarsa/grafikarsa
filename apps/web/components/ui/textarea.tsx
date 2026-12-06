import * as React from "react"
import { cn } from "@/lib/cn"

function Textarea({ className, ...props }: React.ComponentProps<"textarea">) {
  return (
    <textarea
      data-slot="textarea"
      className={cn(
        "field-sizing-content min-h-24 w-full rounded-xl border border-border-strong bg-background px-3.5 py-3 text-[15px] text-foreground transition-[color,box-shadow] outline-none placeholder:text-foreground-muted disabled:cursor-not-allowed disabled:opacity-50",
        "focus-visible:border-foreground focus-visible:ring-2 focus-visible:ring-foreground focus-visible:ring-offset-0",
        "aria-invalid:border-danger-solid",
        className
      )}
      {...props}
    />
  )
}

export { Textarea }
