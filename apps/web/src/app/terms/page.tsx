import type { Metadata } from "next";
import Link from "next/link";
import { LegalPage } from "@/components/legal-page";

export const metadata: Metadata = { title: "Terms of Service — Zuno" };

export default function TermsPage() {
  return (
    <LegalPage eyebrow="Legal" title="Terms of Service">
      <p>
        These terms cover the hosted Zuno service. Zuno is also open source and can be
        self-hosted under its own license. By creating an account or using the hosted
        service, you agree to these terms.
      </p>

      <h2>The service is free</h2>
      <p>
        Hosted Zuno is provided free of charge. There are no paid plans, subscriptions,
        or checkout flows. You pay your model provider directly for the tokens and
        requests you send through Zuno. Zuno does not resell provider credits.
      </p>

      <h2>Your account</h2>
      <ul>
        <li>Provide a valid email address and keep your password secure.</li>
        <li>You are responsible for activity under your account, API keys, and provider keys.</li>
        <li>Do not share an account in a way that bypasses rate limits or isolates another tenant.</li>
        <li>Tell the operator promptly if you believe your account or keys were compromised.</li>
      </ul>

      <h2>Acceptable use</h2>
      <p>You may not use hosted Zuno to:</p>
      <ul>
        <li>Break the law, infringe rights, distribute malware, or facilitate fraud or spam.</li>
        <li>Attack, probe, overload, or bypass the service&apos;s security or rate limits.</li>
        <li>Resell raw gateway capacity or provide access to people who have been suspended.</li>
        <li>Violate the terms of the model provider you connect, including its usage policies.</li>
        <li>Make high-impact decisions about people without appropriate human review.</li>
      </ul>

      <h2>Your content and provider keys</h2>
      <p>
        You keep ownership of the prompts and other content you send. You authorize Zuno
        to forward that content to the provider you select so it can return a response.
        If you add your own provider key, you confirm that you are allowed to use it and
        that the provider&apos;s terms apply to your use. If the operator supplies platform
        provider credentials, your requests may be sent through that account; the
        provider&apos;s terms still apply. Zuno stores provider secrets encrypted and stores
        gateway API keys only as a prefix and hash.
      </p>

      <h2>Free-tier limits and availability</h2>
      <p>
        The service applies request, signup, login, and API-key limits to protect the
        shared deployment. The service is provided as-is, without a service-level
        agreement. Features, limits, and availability may change, and accounts may be
        suspended to protect the service, other users, or third parties.
      </p>

      <h2>Open-source software</h2>
      <p>
        The Zuno repository is MIT-licensed. The embedded ContextDrop engine is
        Apache-2.0 licensed. Those licenses govern the source code; these terms govern
        your use of this hosted instance.
      </p>

      <h2>Termination and data</h2>
      <p>
        You may stop using the service at any time. The operator may suspend or remove
        an account that violates these terms, creates a security risk, or is required to
        be removed by law. To request account deletion, contact the operator through the
        project issue tracker. See the <Link href="/privacy">Privacy Notice</Link> for how
        data is handled.
      </p>

      <h2>Disclaimers and liability</h2>
      <p>
        Zuno does not control model providers and is not responsible for their outputs,
        availability, or charges. To the maximum extent permitted by law, the hosted
        service is provided without warranties, and the operator is not liable for
        indirect, incidental, or consequential damages. Because the hosted service is
        free, aggregate liability is limited to the maximum extent permitted by law.
      </p>

      <h2>Changes and contact</h2>
      <p>
        These terms may be updated as the service changes. The updated date at the top
        of this page will change when they do. Questions, abuse reports, and deletion
        requests can be opened at{" "}
        <a
          href="https://github.com/CyberBoyNitin/Zuno/issues"
          target="_blank"
          rel="noreferrer"
        >
          github.com/CyberBoyNitin/Zuno/issues
        </a>
        .
      </p>
    </LegalPage>
  );
}
