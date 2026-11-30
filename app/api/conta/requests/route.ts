import { NextResponse } from "next/server";
import { getSessionUser, readSessionCookie } from "@/lib/auth";
import { getStore } from "@/lib/db";
import { createRequest, toPublicFeatureRequest } from "@/lib/feature-requests";
import { explainUserError } from "@/lib/user-messages";

export const dynamic = "force-dynamic";
export const runtime = "nodejs";

export async function POST(req: Request) {
  const current = await getSessionUser(readSessionCookie(req));
  if (!current) return NextResponse.json({ error: explainUserError("unauthorized") }, { status: 401 });
  let body: Record<string, unknown>;
  try { body = await req.json(); } catch { return NextResponse.json({ error: explainUserError("invalid_request") }, { status: 400 }); }
  try {
    const item = await createRequest(await getStore(), current.user.id, {
      title: String(body.title ?? ""),
      description: String(body.description ?? ""),
      category: String(body.category ?? ""),
      fileName: typeof body.fileName === "string" ? body.fileName : null,
      fileSize: typeof body.fileSize === "number" ? body.fileSize : null,
      fileSha256: typeof body.fileSha256 === "string" ? body.fileSha256 : null,
      fileBlobPathname: typeof body.fileBlobPathname === "string" ? body.fileBlobPathname : null,
      appVersion: typeof body.appVersion === "string" ? body.appVersion : null,
      appIcon: typeof body.appIcon === "string" ? body.appIcon : null,
      appPlatform: body.appPlatform === "windows" || body.platform === "windows" ? "windows" : "linux",
    });
    return NextResponse.json({ ok: true, item: toPublicFeatureRequest(item) }, { status: 201 });
  } catch (error) {
    return NextResponse.json({
      error: explainUserError(error instanceof Error ? error.message : "invalid_request"),
    }, { status: 400 });
  }
}
