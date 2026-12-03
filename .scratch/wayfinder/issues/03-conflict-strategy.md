# Conflict strategy

Type: grilling
Status: resolved
Blocked by: 02
Spec: ../../../docs/specs/booking.md §3.3, §5.5

## Question

Как гарантируем, что один слот не займут дважды, включая конкурентные запросы?

## Answer

Бронирование идёт в транзакции: глобальный `pg_advisory_xact_lock`, затем проверка пересечения только по `confirmed`, затем вставка. Пересечение — `a.startAt < b.endAt && a.endAt > b.startAt`; встык разрешено. Отменённая встреча слот не занимает. При гонке один запрос получает `201`, второй — `409 slot_taken`. Решение зафиксировано в `docs/adr/0002-postgres-advisory-lock.md`.
