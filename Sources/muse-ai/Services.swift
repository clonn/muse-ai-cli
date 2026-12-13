import Contacts
import EventKit
import Foundation

func checkService(_ name: String, request: Bool) async throws -> Bool {
    switch name {
    case "calendar":
        if EKEventStore.authorizationStatus(for: .event) == .fullAccess { return true }
        return request ? try await EKEventStore().requestFullAccessToEvents() : false
    case "reminders":
        if EKEventStore.authorizationStatus(for: .reminder) == .fullAccess { return true }
        return request ? try await EKEventStore().requestFullAccessToReminders() : false
    case "contacts":
        let status = CNContactStore.authorizationStatus(for: .contacts)
        if status == .authorized { return true }
        return request ? try await CNContactStore().requestAccess(for: .contacts) : false
    default: throw CLIError("Expected calendar, reminders or contacts.")
    }
}

func requireService(_ name: String) async throws {
    guard try await checkService(name, request: false) else {
        throw CLIError("Permission unavailable. Use muse-ai access request " + name + " to request access.")
    }
}

func events(_ from: String, _ to: String, query: String?) async throws {
    let format = ISO8601DateFormatter()
    guard let start = format.date(from: from), let end = format.date(from: to), end > start,
          end.timeIntervalSince(start) <= 366 * 24 * 3600 else {
        throw CLIError("Supply an increasing ISO-8601 interval with timezone, at most 366 days.")
    }
    try await requireService("calendar")
    let store = EKEventStore()
    let predicate = store.predicateForEvents(withStart: start, end: end, calendars: nil)
    let events = store.events(matching: predicate).filter { event in
        query.map { (event.title ?? "").localizedCaseInsensitiveContains($0) } ?? true
    }.sorted { $0.startDate < $1.startDate }
    try json(events.map { event -> [String: Any] in
        ["id": event.calendarItemIdentifier, "title": event.title ?? "", "calendar": event.calendar.title,
         "start": format.string(from: event.startDate), "end": format.string(from: event.endDate), "all_day": event.isAllDay]
    })
}

func reminders() async throws {
    try await requireService("reminders")
    let store = EKEventStore()
    let predicate = store.predicateForIncompleteReminders(withDueDateStarting: nil, ending: nil, calendars: nil)
    let items: [EKReminder]? = await withCheckedContinuation { continuation in
        _ = store.fetchReminders(matching: predicate) { continuation.resume(returning: $0) }
    }
    guard let items else { throw CLIError("EventKit could not fetch reminders.") }
    try json(items.map { item in
        ["id": item.calendarItemIdentifier, "title": item.title ?? "", "list": item.calendar.title]
    })
}

func contacts(named query: String) async throws {
    guard !query.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty else { throw CLIError("Supply a contact name.") }
    try await requireService("contacts")
    let store = CNContactStore()
    let fields = [CNContactIdentifierKey, CNContactGivenNameKey, CNContactFamilyNameKey, CNContactOrganizationNameKey] as [CNKeyDescriptor]
    let matches = try store.unifiedContacts(matching: CNContact.predicateForContacts(matchingName: query), keysToFetch: fields)
    try json(matches.map { contact in
        ["id": contact.identifier, "given_name": contact.givenName, "family_name": contact.familyName, "organization": contact.organizationName]
    })
}
