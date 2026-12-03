(function () {
    document.addEventListener("submit", async function (event) {
        const form = event.target.closest("[data-booking-form]");
        if (!form || !window.CalendarApi) {
            return;
        }

        event.preventDefault();

        const data = new FormData(form);
        const eventTypeId = form.getAttribute("data-event-type-id");
        const payload = {
            eventTypeId: eventTypeId,
            startAt: data.get("start"),
            guestName: data.get("guestName"),
            guestEmail: data.get("guestEmail"),
            comment: data.get("comment") || undefined,
        };

        const result = await window.CalendarApi.bookingsCreate({ body: payload });
        if (result.data) {
            const date = data.get("date") || "";
            window.location.href =
                "/book/" + eventTypeId + "?date=" + encodeURIComponent(date) + "&booked=1";
            return;
        }

        let message = "Не удалось создать встречу. Попробуйте ещё раз.";
        const status = result.response ? result.response.status : 0;
        if (status === 409) {
            message = "Этот слот уже занят. Выберите другой.";
        } else if (status === 422) {
            message = "Проверьте имя, email и комментарий.";
        } else if (status === 404) {
            message = "Тип встречи больше недоступен.";
        }

        const errorBox = form.querySelector("[data-booking-error]");
        if (errorBox) {
            errorBox.textContent = message;
            errorBox.hidden = false;
        } else {
            window.alert(message);
        }
    });
})();
