import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar"
import { cn } from "@/lib/cn"

const AVATAR_COLORS = [
  "bg-avatar-1",
  "bg-avatar-2",
  "bg-avatar-3",
  "bg-avatar-4",
  "bg-avatar-5",
  "bg-avatar-6",
] as const

const AVATAR_SIZES = {
  sm: "size-6",
  md: "size-10",
  lg: "size-14",
  xl: "size-[134px]",
} as const

const INITIALS_TEXT = {
  sm: "text-[10px]",
  md: "text-sm",
  lg: "text-xl",
  xl: "text-[40px]",
} as const

type UserAvatarSize = keyof typeof AVATAR_SIZES

function hashSeed(seed: string): number {
  let hash = 0

  for (let index = 0; index < seed.length; index += 1) {
    hash = (hash * 31 + seed.charCodeAt(index)) >>> 0
  }

  return hash
}

function initials(name: string): string {
  const words = name.trim().split(/\s+/).filter(Boolean)

  if (words.length === 0) {
    return "?"
  }

  const first = Array.from(words[0])[0] ?? ""
  const last = words.length > 1 ? Array.from(words[words.length - 1])[0] ?? "" : ""

  return `${first}${last}`.toUpperCase()
}

export function UserAvatar({
  name,
  src,
  seed,
  size = "md",
}: {
  name: string
  src?: string | null
  seed: string
  size?: UserAvatarSize
}) {
  const color = AVATAR_COLORS[hashSeed(seed) % AVATAR_COLORS.length]

  return (
    <Avatar className={cn(AVATAR_SIZES[size])}>
      {src ? <AvatarImage src={src} alt={name} /> : null}
      <AvatarFallback className={cn("font-semibold text-foreground", INITIALS_TEXT[size], color)}>
        {initials(name)}
      </AvatarFallback>
    </Avatar>
  )
}
