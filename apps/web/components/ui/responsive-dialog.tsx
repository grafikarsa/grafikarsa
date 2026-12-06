"use client"

import * as React from "react"
import {
  Dialog,
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog"
import {
  Drawer,
  DrawerClose,
  DrawerContent,
  DrawerDescription,
  DrawerFooter,
  DrawerHeader,
  DrawerTitle,
  DrawerTrigger,
} from "@/components/ui/drawer"
import { useMediaQuery } from "@/hooks/use-media-query"

const ResponsiveDialogContext = React.createContext(true)

type ResponsiveDialogProps = {
  open?: boolean
  defaultOpen?: boolean
  onOpenChange?: (open: boolean) => void
  children: React.ReactNode
}

function ResponsiveDialog({
  children,
  ...props
}: ResponsiveDialogProps) {
  const isDesktop = useMediaQuery("(min-width: 640px)")

  return (
    <ResponsiveDialogContext.Provider value={isDesktop}>
      {isDesktop ? (
        <Dialog {...props}>{children}</Dialog>
      ) : (
        <Drawer {...props}>{children}</Drawer>
      )}
    </ResponsiveDialogContext.Provider>
  )
}

type ResponsiveDialogTriggerProps = React.ComponentProps<"button"> & {
  asChild?: boolean
}

function ResponsiveDialogTrigger(props: ResponsiveDialogTriggerProps) {
  const isDesktop = React.useContext(ResponsiveDialogContext)

  return isDesktop ? <DialogTrigger {...props} /> : <DrawerTrigger {...props} />
}

function ResponsiveDialogContent({
  title,
  description,
  children,
  footer,
}: {
  title: string
  description?: string
  children: React.ReactNode
  footer?: React.ReactNode
}) {
  const isDesktop = React.useContext(ResponsiveDialogContext)

  if (isDesktop) {
    return (
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
          {description ? (
            <DialogDescription>{description}</DialogDescription>
          ) : null}
        </DialogHeader>
        <div className="text-[15px] text-foreground">{children}</div>
        {footer ? <DialogFooter>{footer}</DialogFooter> : null}
      </DialogContent>
    )
  }

  return (
    <DrawerContent>
      <DrawerHeader className="text-left">
        <DrawerTitle>{title}</DrawerTitle>
        {description ? (
          <DrawerDescription>{description}</DrawerDescription>
        ) : null}
      </DrawerHeader>
      <div className="px-4 text-[15px] text-foreground">{children}</div>
      {footer ? <DrawerFooter>{footer}</DrawerFooter> : null}
    </DrawerContent>
  )
}

function ResponsiveDialogClose(
  props: React.ComponentProps<typeof DialogClose>
) {
  const isDesktop = React.useContext(ResponsiveDialogContext)

  return isDesktop ? <DialogClose {...props} /> : <DrawerClose {...props} />
}

export {
  ResponsiveDialog,
  ResponsiveDialogTrigger,
  ResponsiveDialogContent,
  ResponsiveDialogClose,
}
