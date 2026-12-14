export const dynamic = "force-dynamic";

export function GET() {
  return Response.json(
    { hosted: process.env.SAAS_MODE === "true" },
    { headers: { "Cache-Control": "no-store" } }
  );
}
