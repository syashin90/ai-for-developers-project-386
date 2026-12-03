const { test, expect } = require("@playwright/test");

test("guest books and cancels a meeting", async ({ page, request }) => {
    const stamp = Date.now();
    const title = `E2E ${stamp}`;
    const guestName = `E2E Гость ${stamp}`;

    const created = await request.post("/api/event-types", {
        data: {
            title,
            description: "Проверка браузерного сценария",
            durationMin: 30,
        },
    });
    expect(created.status()).toBe(201);
    const eventType = await created.json();

    try {
        await page.goto("/");
        const typeCard = page.locator(`a[href="/book/${eventType.id}"]`);
        await expect(typeCard).toBeVisible();
        await typeCard.click();
        await expect(page.getByRole("heading", { name: title })).toBeVisible();

        const dateLink = page
            .locator(`a[href*="/book/${eventType.id}?date="]`)
            .filter({ hasText: "свободно" })
            .first();
        await expect(dateLink).toBeVisible();
        await dateLink.click();

        const slotLink = page.locator('a[href*="start="]').first();
        await expect(slotLink).toBeVisible();
        const slotHref = await slotLink.getAttribute("href");
        const slotParams = new URLSearchParams(slotHref.split("?")[1]);
        const date = slotParams.get("date");
        const start = slotParams.get("start");
        const startTime = new Date(start).toISOString().slice(11, 16);
        const endTime = new Date(new Date(start).getTime() + 30 * 60 * 1000)
            .toISOString()
            .slice(11, 16);
        await slotLink.click();

        await expect(page.locator('script[src="/static/sdk.js"]')).toHaveCount(1);
        expect(await page.evaluate(() => Boolean(window.CalendarApi))).toBe(true);

        await page.getByLabel("Имя").fill(guestName);
        await page.getByLabel("Email").fill("e2e@example.com");
        await page.getByRole("button", { name: "Подтвердить запись" }).click();
        await expect(page.getByText("Встреча создана")).toBeVisible();

        await page.goto(`/book/${eventType.id}?date=${date}`);
        await expect(
            page.getByText(new RegExp(`${startTime}–${endTime}\\s*·\\s*занято`)),
        ).toBeVisible();

        await page.goto("/events");
        const card = page.locator("article").filter({ hasText: guestName });
        await expect(card).toBeVisible();
        await card.getByRole("button", { name: "Отменить" }).click();
        await expect(page.locator("article").filter({ hasText: guestName })).toHaveCount(0);
    } finally {
        await request.delete(`/api/event-types/${eventType.id}`);
    }
});

test("guest sees a clear conflict message", async ({ page, request }) => {
    const stamp = Date.now();
    const title = `E2E conflict ${stamp}`;

    const created = await request.post("/api/event-types", {
        data: {
            title,
            description: "Проверка конфликта",
            durationMin: 30,
        },
    });
    expect(created.status()).toBe(201);
    const eventType = await created.json();

    try {
        const availabilityResponse = await request.get(
            `/api/event-types/${eventType.id}/availability`,
        );
        const availability = await availabilityResponse.json();
        const day = availability.days.find((item) => item.freeCount > 0);
        const slot = day.slots.find((item) => item.available);

        await page.goto(
            `/book/${eventType.id}?date=${day.date}&start=${encodeURIComponent(slot.startAt)}`,
        );
        await page.getByLabel("Имя").fill("E2E Конфликт");
        await page.getByLabel("Email").fill("conflict@example.com");

        const competing = await request.post("/api/bookings", {
            data: {
                eventTypeId: eventType.id,
                startAt: slot.startAt,
                guestName: "Другой гость",
                guestEmail: "other@example.com",
            },
        });
        expect(competing.status()).toBe(201);
        const competingBooking = await competing.json();

        try {
            await page.getByRole("button", { name: "Подтвердить запись" }).click();
            await expect(page.locator("[data-booking-error]")).toBeVisible();
            await expect(page.getByText("Этот слот уже занят")).toBeVisible();
        } finally {
            await request.delete(`/api/bookings/${competingBooking.id}`);
        }
    } finally {
        await request.delete(`/api/event-types/${eventType.id}`);
    }
});
