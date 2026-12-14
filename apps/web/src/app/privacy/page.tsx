import type { Metadata } from "next";
import Link from "next/link";
import { LegalPage } from "@/components/legal-page";

export const metadata: Metadata = { title: "Privacy Notice — Zuno" };

export default function PrivacyPage() {
  return (
    <LegalPage eyebrow="Legal" title="Privacy Notice">
      <p>
        This notice describes the data handled by the hosted Zuno service. Zuno is an
        open-source AI gateway: it forwards your requests to the model provider you
        configure and shows you cost, routing, cache, and compression telemetry.
      </p>

      <h2>Data we collect</h2>
      <ul>
        <li><strong>Account data:</strong> email address, password hash, organization name, and membership role.</li>
        <li><strong>Authentication data:</strong> a random session token stored in an HttpOnly cookie; the server stores only its hash.</li>
        <li><strong>Gateway API keys:</strong> a short prefix and a hash. The full key is shown once and is not stored.</li>
        <li><strong>Provider configuration:</strong> provider name, base URL, key hint, and an encrypted provider secret.</li>
        <li><strong>Request metadata:</strong> models, token counts, estimated cost, latency, status, request IDs, content hashes, and ContextDrop compression counts.</li>
        <li><strong>Security data:</strong> audit events, IP addresses used for rate limiting and abuse prevention, and reverse-proxy access logs.</li>
      </ul>

      <h2>Prompt and response content</h2>
      <p>
        Zuno processes prompts and provider responses to return results and record
        metadata. Request messages are stored as content hashes, not raw text, so the
        dashboard can show routing and compression behavior without retaining prompts.
      </p>
      <p>
        Responses may be cached to answer repeat requests. Exact-match cache entries live
        in Redis for the configured cache TTL. Semantic caching is off by default; when
        you enable it, response bodies and vector embeddings are also stored in Postgres
        for the same TTL. Hosted Zuno caps this TTL at 24 hours and purges expired
        entries. With semantic caching off, response bodies are not persisted in
        Postgres. Cache entries are scoped to your organization.
      </p>
      <p>
        Your provider receives the prompt and response content under its own privacy
        terms. If the operator configures platform provider keys, requests may be sent
        through the operator&apos;s provider account. Zuno does not use prompt or response
        content for advertising.
      </p>

      <h2>Cookies</h2>
      <p>
        Zuno uses one essential session cookie, <code>zuno_session</code>, to keep you
        signed in. It is HttpOnly, SameSite=Lax, and Secure on the hosted HTTPS
        deployment. The marketing site does not use advertising cookies.
      </p>

      <h2>How we use data</h2>
      <ul>
        <li>Provide signup, login, API keys, routing, cost tracking, and dashboard features.</li>
        <li>Enforce free-tier limits and prevent abuse, fraud, and security incidents.</li>
        <li>Diagnose failures and improve reliability.</li>
        <li>Comply with legal obligations and respond to valid requests.</li>
      </ul>

      <h2>Sharing</h2>
      <p>
        We send request content to the model provider you choose. Infrastructure
        providers may process data on our behalf to host the service. We may disclose
        data if required by law or to protect the service, users, or third parties. We do
        not sell personal data or use it for advertising.
      </p>

      <h2>Retention</h2>
      <p>
        Account data and request metadata are retained while the account is active.
        Reverse-proxy and application logs are retained according to the operator&apos;s
        log rotation policy. Database backups are kept for up to 14 days by default. To
        request deletion, contact the operator through the project issue tracker; some
        security and legal records may be retained where required.
      </p>

      <h2>Security</h2>
      <p>
        Provider secrets are encrypted with AES-256-GCM, gateway API keys are hashed,
        sessions are random and stored as hashes, and tenant-owned records carry an
        organization ID. No system is perfectly secure, so use a unique password and
        rotate keys if you suspect compromise.
      </p>

      <h2>Children</h2>
      <p>
        The service is not directed to children under 13, and you must be old enough to
        consent to data processing in your jurisdiction to create an account.
      </p>

      <h2>Changes and contact</h2>
      <p>
        This notice may be updated as the service changes. The updated date at the top
        will change when it does. Privacy questions and deletion requests can be opened
        at{" "}
        <a
          href="https://github.com/CyberBoyNitin/Zuno/issues"
          target="_blank"
          rel="noreferrer"
        >
          github.com/CyberBoyNitin/Zuno/issues
        </a>
        . See the <Link href="/terms">Terms of Service</Link> for the service terms.
      </p>
    </LegalPage>
  );
}
