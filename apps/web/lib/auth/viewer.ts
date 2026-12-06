import { cache } from "react";
import { cookies } from "next/headers";

import { getAuthSession } from "@/lib/api/gen/endpoints/autentikasi/autentikasi";
import type { SessionUser } from "@/lib/api/gen/model";

export type Viewer = SessionUser;

// The generated client wraps the payload only in types, not at runtime, so
// accept both the raw session body and the generated response envelope.
function readViewer(payload: unknown): Viewer | null {
  if (typeof payload !== "object" || payload === null) {
    return null;
  }

  const value = payload as {
    user?: Viewer | null;
    data?: { user?: Viewer | null };
  };
  const session = value.data ?? value;

  return session.user ?? null;
}

export const getViewer = cache(async (): Promise<Viewer | null> => {
  const cookieStore = await cookies();

  try {
    const session = await getAuthSession({
      headers: { Cookie: cookieStore.toString() },
    });

    return readViewer(session);
  } catch {
    return null;
  }
});
