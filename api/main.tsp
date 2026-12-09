import "@typespec/http";

using TypeSpec.Http;

@service(#{ title: "Calendar API" })
namespace Calendar;

@doc("Тип встречи, который создаёт владелец.")
model EventType {
  @doc("UUID типа встречи.")
  id: string;

  @doc("Название типа встречи.")
  title: string;

  @doc("Описание типа встречи.")
  description: string;

  @doc("Длительность встречи в минутах.")
  durationMin: int32;

  @doc("Момент архивации; null для активного типа.")
  archivedAt: utcDateTime | null;

  @doc("Момент создания типа.")
  createdAt: utcDateTime;
}

@doc("Слот встречи.")
model Slot {
  @doc("Начало слота.")
  startAt: utcDateTime;

  @doc("Конец слота.")
  endAt: utcDateTime;

  @doc("Свободен ли слот.")
  available: boolean;
}

@doc("Доступность на один день.")
model DayAvailability {
  @doc("Дата в формате YYYY-MM-DD.")
  date: string;

  @doc("Количество свободных слотов.")
  freeCount: int32;

  @doc("Слоты дня.")
  slots: Slot[];
}

@doc("Доступность типа встречи на 14 дней.")
model Availability {
  @doc("UUID типа встречи.")
  eventTypeId: string;

  @doc("Дни окна бронирования.")
  days: DayAvailability[];
}

@doc("Данные для создания встречи.")
model BookingCreate {
  @doc("UUID типа встречи.")
  eventTypeId: string;

  @doc("Начало встречи в UTC.")
  startAt: utcDateTime;

  @doc("Имя гостя.")
  guestName: string;

  @doc("Email гостя.")
  guestEmail: string;

  @doc("Комментарий гостя.")
  comment?: string;
}

@doc("Статус встречи.")
enum BookingStatus {
  confirmed,
  cancelled,
}

@doc("Созданная встреча.")
model Booking {
  @doc("UUID встречи.")
  id: string;

  @doc("UUID типа встречи.")
  eventTypeId: string;

  @doc("Название типа встречи.")
  eventTypeTitle: string;

  @doc("Имя гостя.")
  guestName: string;

  @doc("Email гостя.")
  guestEmail: string;

  @doc("Комментарий гостя.")
  comment?: string | null;

  @doc("Начало встречи.")
  startAt: utcDateTime;

  @doc("Конец встречи.")
  endAt: utcDateTime;

  @doc("Статус встречи.")
  status: BookingStatus;

  @doc("Момент создания.")
  createdAt: utcDateTime;
}

@doc("Тип встречи создан.")
model EventTypeCreated {
  @statusCode statusCode: 201;
  @body body: EventType;
}

@doc("Встреча создана.")
model BookingCreated {
  @statusCode statusCode: 201;
  @body body: Booking;
}

@doc("Успешно, без тела.")
model NoContent {
  @statusCode statusCode: 204;
}

@doc("Не найдено.")
model NotFound {
  @statusCode statusCode: 404;
  @body body: Error;
}

@doc("Внутренняя ошибка сервера.")
model InternalError {
  @statusCode statusCode: 500;
  @body body: Error;
}

@doc("База данных недоступна.")
model ServiceUnavailable {
  @statusCode statusCode: 503;
  @body body: Error;
}

@doc("Слот занят.")
model Conflict {
  @statusCode statusCode: 409;
  @body body: Error;
}

@doc("Ошибка валидации.")
model ValidationFailed {
  @statusCode statusCode: 422;
  @body body: Error;
}

@doc("Данные для создания типа встречи.")
model EventTypeCreate {
  @doc("Название типа встречи.")
  title: string;

  @doc("Описание типа встречи.")
  description?: string;

  @doc("Длительность встречи в минутах.")
  durationMin: int32;
}

@doc("Ошибка API.")
model Error {
  error: string;
}

@route("/api/event-types")
interface EventTypes {
  @doc("Список типов встреч. По умолчанию только активные.")
  @get
  list(@query includeArchived?: boolean): EventType[] | InternalError | ServiceUnavailable;

  @doc("Создать тип встречи.")
  @post
  create(@body body: EventTypeCreate): EventTypeCreated | ValidationFailed;

  @doc("Архивировать тип встречи.")
  @delete
  @route("/{id}")
  archive(@path id: string): NoContent | NotFound;

  @doc("Доступность типа встречи на 14 дней.")
  @get
  @route("/{id}/availability")
  availability(@path id: string): Availability | NotFound;
}

@route("/api/bookings")
interface Bookings {
  @doc("Создать встречу.")
  @post
  create(@body body: BookingCreate): BookingCreated | NotFound | Conflict | ValidationFailed;

  @doc("Предстоящие подтверждённые встречи.")
  @get
  list(): Booking[] | InternalError | ServiceUnavailable;

  @doc("Отменить встречу.")
  @delete
  @route("/{id}")
  cancel(@path id: string): NoContent | NotFound;
}
