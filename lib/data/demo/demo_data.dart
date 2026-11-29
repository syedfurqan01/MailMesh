import '../models/account.dart';
import '../models/email.dart';

/// Realistic demo data for Phase 1. No real accounts or network calls.
abstract final class DemoData {
  static final List<EmailAccount> accounts = [
    const EmailAccount(
      id: 'demo',
      email: 'you@mailmesh.demo',
      displayName: 'You (Demo)',
      provider: AccountProvider.demo,
      isConnected: false,
      isDemo: true,
    ),
    const EmailAccount(
      id: 'gmail-placeholder',
      email: 'you@gmail.com',
      displayName: 'Gmail (Coming soon)',
      provider: AccountProvider.gmail,
      isConnected: false,
      isDemo: true,
    ),
    const EmailAccount(
      id: 'outlook-placeholder',
      email: 'you@outlook.com',
      displayName: 'Outlook (Coming soon)',
      provider: AccountProvider.outlook,
      isConnected: false,
      isDemo: true,
    ),
  ];

  static final List<Email> emails = [
    Email(
      id: 'e1',
      from: const EmailAddress(email: 'alex.chen@novatech.io', name: 'Alex Chen'),
      to: const [EmailAddress(email: 'you@mailmesh.demo', name: 'You')],
      subject: 'Q4 product roadmap — need your input by Friday',
      snippet:
          'Hey — attaching the draft roadmap. Could you review the AI section and send notes before EOD Friday?',
      body: '''Hi,

I've put together the Q4 product roadmap draft. The AI features section still needs your perspective on prioritization.

Could you take a look and send any notes before end of day Friday? Happy to jump on a quick call if easier.

Thanks,
Alex''',
      receivedAt: DateTime.now().subtract(const Duration(minutes: 12)),
      isRead: false,
      isStarred: true,
      labels: ['Work', 'Important'],
    ),
    Email(
      id: 'e2',
      from: const EmailAddress(email: 'sarah@designstudio.co', name: 'Sarah Kim'),
      to: const [EmailAddress(email: 'you@mailmesh.demo', name: 'You')],
      subject: 'Updated brand guidelines for MailMesh',
      snippet:
          'Here are the final brand tokens and component specs. Liquid glass variants are on pages 12–18.',
      body: '''Hi there,

Attached are the finalized brand guidelines. The Liquid Glass surfaces, elevation tokens, and motion specs are covered in detail.

Let me know if anything needs adjustment before we hand off to engineering.

Best,
Sarah''',
      receivedAt: DateTime.now().subtract(const Duration(hours: 2)),
      isRead: false,
      hasAttachments: true,
      labels: ['Design'],
    ),
    Email(
      id: 'e3',
      from: const EmailAddress(email: 'noreply@github.com', name: 'GitHub'),
      to: const [EmailAddress(email: 'you@mailmesh.demo', name: 'You')],
      subject: '[MailMesh] Your workflow run completed successfully',
      snippet: 'Build Android APK and Web — success. Artifacts available for 90 days.',
      body: '''GitHub Actions

Workflow: Build Android APK and Web
Repository: syedfurqan01/MailMesh
Status: Success

Artifacts will be available for 90 days.

— GitHub''',
      receivedAt: DateTime.now().subtract(const Duration(hours: 5)),
      isRead: true,
      labels: ['Notifications'],
    ),
    Email(
      id: 'e4',
      from: const EmailAddress(email: 'jordan@startup.fund', name: 'Jordan Lee'),
      to: const [EmailAddress(email: 'you@mailmesh.demo', name: 'You')],
      subject: 'Intro: privacy-first email + AI',
      snippet:
          'Loved the vision deck. Would be great to intro you to our partner who focuses on consumer privacy tools.',
      body: '''Hey,

Really enjoyed the vision for MailMesh. Privacy + unified inbox + local-first AI is a strong combination.

I'd like to introduce you to Maya at Horizon Ventures — they specialize in privacy-preserving consumer software. Open to a warm intro?

Jordan''',
      receivedAt: DateTime.now().subtract(const Duration(hours: 8)),
      isRead: true,
      isStarred: true,
      labels: ['Investors'],
    ),
    Email(
      id: 'e5',
      from: const EmailAddress(email: 'team@figma.com', name: 'Figma'),
      to: const [EmailAddress(email: 'you@mailmesh.demo', name: 'You')],
      subject: 'Your team has 3 new comments on Inbox redesign',
      snippet: 'Alex, Sarah, and Priya left feedback on the mobile navigation frame.',
      body: '''Figma notifications

Your team left 3 new comments on "Inbox redesign — mobile navigation".

Open the file to review and reply.

— The Figma team''',
      receivedAt: DateTime.now().subtract(const Duration(days: 1)),
      isRead: true,
      labels: ['Design', 'Notifications'],
    ),
    Email(
      id: 'e6',
      from: const EmailAddress(email: 'priya@mailmesh.dev', name: 'Priya Nair'),
      to: const [EmailAddress(email: 'you@mailmesh.demo', name: 'You')],
      subject: 'Architecture notes: provider adapters',
      snippet:
          'Drafted the interface for Gmail / Outlook / IMAP adapters. Keeping Phase 1 demo-only as agreed.',
      body: '''Hi,

I've sketched the EmailProvider interface and the adapter boundaries so Phase 2 can plug in real sync without touching the UI layer.

No OAuth or network code yet — pure contracts and demo repository.

Review when you have a moment?

Priya''',
      receivedAt: DateTime.now().subtract(const Duration(days: 1, hours: 4)),
      isRead: true,
      labels: ['Engineering'],
    ),
    Email(
      id: 'e7',
      from: const EmailAddress(email: 'newsletter@theverge.com', name: 'The Verge'),
      to: const [EmailAddress(email: 'you@mailmesh.demo', name: 'You')],
      subject: 'The future of email clients is privacy',
      snippet: 'A new wave of clients is betting that users will trade features for control of their data.',
      body: '''The Verge Daily

A growing number of email clients are positioning privacy and local processing as the next battleground after unified inboxes.

Read the full piece on theverge.com.

— The Verge''',
      receivedAt: DateTime.now().subtract(const Duration(days: 2)),
      isRead: true,
      labels: ['News'],
    ),
    Email(
      id: 'e8',
      from: const EmailAddress(email: 'support@stripe.com', name: 'Stripe'),
      to: const [EmailAddress(email: 'you@mailmesh.demo', name: 'You')],
      subject: 'Your payout is on the way',
      snippet: 'A payout of \$1,240.00 is expected to arrive in your bank account within 2 business days.',
      body: '''Stripe

Your recent payout of \$1,240.00 is on its way to the bank account ending in ••42.

Expected arrival: within 2 business days.

View details in your Stripe Dashboard.

— Stripe''',
      receivedAt: DateTime.now().subtract(const Duration(days: 2, hours: 6)),
      isRead: true,
      labels: ['Finance'],
    ),
    Email(
      id: 'e9',
      from: const EmailAddress(email: 'maya@horizon.vc', name: 'Maya Okonkwo'),
      to: const [EmailAddress(email: 'you@mailmesh.demo', name: 'You')],
      subject: 'Following up from Jordan’s intro',
      snippet:
          'Would love to learn more about the local AI approach and your roadmap for Android + Web.',
      body: '''Hi,

Jordan connected us. I'm interested in how you're thinking about on-device AI for email summarization and triage without sending content to the cloud.

Are you free for a 30-minute call next week?

Maya Okonkwo
Horizon Ventures''',
      receivedAt: DateTime.now().subtract(const Duration(days: 3)),
      isRead: false,
      isStarred: true,
      labels: ['Investors'],
    ),
    Email(
      id: 'e10',
      from: const EmailAddress(email: 'calendar-notification@google.com', name: 'Google Calendar'),
      to: const [EmailAddress(email: 'you@mailmesh.demo', name: 'You')],
      subject: 'Reminder: Design critique tomorrow at 10:00',
      snippet: 'Design critique — Inbox & AI assistant flows. 10:00–11:00, Zoom.',
      body: '''Google Calendar

Reminder: Design critique tomorrow at 10:00.

Title: Design critique — Inbox & AI assistant flows
When: Tomorrow, 10:00–11:00
Where: Zoom (link in calendar)

— Google Calendar''',
      receivedAt: DateTime.now().subtract(const Duration(days: 3, hours: 2)),
      isRead: true,
      labels: ['Calendar'],
    ),
  ];

  static Email? findById(String id) {
    try {
      return emails.firstWhere((e) => e.id == id);
    } catch (_) {
      return null;
    }
  }
}
