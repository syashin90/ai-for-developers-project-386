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
  list(@query includeArchived?: boolean): EventType[] | Error;

  @doc("Создать тип встречи.")
  @post
  create(@body body: EventTypeCreate): EventType | Error;

  @doc("Архивировать тип встречи.")
  @delete
  @route("/{id}")
  archive(@path id: string): void | Error;
}
