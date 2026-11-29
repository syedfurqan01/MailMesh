import 'package:flutter/foundation.dart';

enum EmailFolder { inbox, sent, drafts, starred, archive, trash }

@immutable
class EmailAddress {
  const EmailAddress({required this.email, this.name});

  final String email;
  final String? name;

  String get displayName => (name != null && name!.isNotEmpty) ? name! : email;

  @override
  String toString() => name != null ? '$name <$email>' : email;
}

@immutable
class Email {
  const Email({
    required this.id,
    required this.from,
    required this.to,
    required this.subject,
    required this.body,
    required this.snippet,
    required this.receivedAt,
    this.cc = const [],
    this.isRead = false,
    this.isStarred = false,
    this.hasAttachments = false,
    this.folder = EmailFolder.inbox,
    this.labels = const [],
    this.accountId = 'demo',
  });

  final String id;
  final EmailAddress from;
  final List<EmailAddress> to;
  final List<EmailAddress> cc;
  final String subject;
  final String body;
  final String snippet;
  final DateTime receivedAt;
  final bool isRead;
  final bool isStarred;
  final bool hasAttachments;
  final EmailFolder folder;
  final List<String> labels;
  final String accountId;

  Email copyWith({
    String? id,
    EmailAddress? from,
    List<EmailAddress>? to,
    List<EmailAddress>? cc,
    String? subject,
    String? body,
    String? snippet,
    DateTime? receivedAt,
    bool? isRead,
    bool? isStarred,
    bool? hasAttachments,
    EmailFolder? folder,
    List<String>? labels,
    String? accountId,
  }) {
    return Email(
      id: id ?? this.id,
      from: from ?? this.from,
      to: to ?? this.to,
      cc: cc ?? this.cc,
      subject: subject ?? this.subject,
      body: body ?? this.body,
      snippet: snippet ?? this.snippet,
      receivedAt: receivedAt ?? this.receivedAt,
      isRead: isRead ?? this.isRead,
      isStarred: isStarred ?? this.isStarred,
      hasAttachments: hasAttachments ?? this.hasAttachments,
      folder: folder ?? this.folder,
      labels: labels ?? this.labels,
      accountId: accountId ?? this.accountId,
    );
  }
}
