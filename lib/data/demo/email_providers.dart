import 'package:flutter_riverpod/flutter_riverpod.dart';
import '../models/email.dart';
import 'demo_data.dart';

/// In-memory demo email state. Ready to be swapped for real repositories later.
class EmailListNotifier extends StateNotifier<List<Email>> {
  EmailListNotifier() : super(List.from(DemoData.emails));

  void markRead(String id) {
    state = [
      for (final e in state)
        if (e.id == id) e.copyWith(isRead: true) else e,
    ];
  }

  void toggleStar(String id) {
    state = [
      for (final e in state)
        if (e.id == id) e.copyWith(isStarred: !e.isStarred) else e,
    ];
  }

  void archive(String id) {
    state = state.where((e) => e.id != id).toList();
  }

  void delete(String id) {
    state = state.where((e) => e.id != id).toList();
  }

  void addDraft({
    required String to,
    required String subject,
    required String body,
  }) {
    final email = Email(
      id: 'draft-${DateTime.now().millisecondsSinceEpoch}',
      from: const EmailAddress(email: 'you@mailmesh.demo', name: 'You'),
      to: [EmailAddress(email: to)],
      subject: subject.isEmpty ? '(no subject)' : subject,
      body: body,
      snippet: body.length > 80 ? '${body.substring(0, 80)}…' : body,
      receivedAt: DateTime.now(),
      isRead: true,
      folder: EmailFolder.drafts,
    );
    state = [email, ...state];
  }
}

final emailListProvider =
    StateNotifierProvider<EmailListNotifier, List<Email>>((ref) {
  return EmailListNotifier();
});

final inboxEmailsProvider = Provider<List<Email>>((ref) {
  final all = ref.watch(emailListProvider);
  return all.where((e) => e.folder == EmailFolder.inbox).toList()
    ..sort((a, b) => b.receivedAt.compareTo(a.receivedAt));
});

final starredEmailsProvider = Provider<List<Email>>((ref) {
  final all = ref.watch(emailListProvider);
  return all.where((e) => e.isStarred).toList()
    ..sort((a, b) => b.receivedAt.compareTo(a.receivedAt));
});

final unreadCountProvider = Provider<int>((ref) {
  final inbox = ref.watch(inboxEmailsProvider);
  return inbox.where((e) => !e.isRead).length;
});

final selectedEmailIdProvider = StateProvider<String?>((ref) => null);

final searchQueryProvider = StateProvider<String>((ref) => '');

final searchResultsProvider = Provider<List<Email>>((ref) {
  final query = ref.watch(searchQueryProvider).trim().toLowerCase();
  final all = ref.watch(emailListProvider);
  if (query.isEmpty) return [];
  return all.where((e) {
    return e.subject.toLowerCase().contains(query) ||
        e.snippet.toLowerCase().contains(query) ||
        e.from.displayName.toLowerCase().contains(query) ||
        e.from.email.toLowerCase().contains(query) ||
        e.body.toLowerCase().contains(query);
  }).toList()
    ..sort((a, b) => b.receivedAt.compareTo(a.receivedAt));
});
