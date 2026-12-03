const { test, expect } = require("@playwright/test");

test("guest books and cancels a meeting", async ({ page, request }) => {
    const title = `E2E ${Date.now()}`;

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
        const availabilityResponse = await request.get(
            `/api/event-types/${eventType.id}/availability`,
        );
        expect(availabilityResponse.ok()).toBeTruthy();
        const availability = await availabilityResponse.json();

        const day = availability.days.find((item) => item.freeCount > 0);
        expect(day).toBeTruthy();
        const slot = day.slots.find((item) => item.available);
        expect(slot).toBeTruthy();

        await page.goto(
            `/book/${eventType.id}?date=${day.date}&start=${encodeURIComponent(slot.startAt)}`,
        );
        await expect(page.getByRole("heading", { name: title })).toBeVisible();

        await page.getByLabel("Имя").fill("E2E Гость");
        await page.getByLabel("Email").fill("e2e@example.com");
        await page.getByRole("button", { name: "Подтвердить запись" }).click();

        await expect(page.getByText("Встреча создана")).toBeVisible();

        await page.goto("/events");
        const card = page.locator("article").filter({ hasText: "E2E Гость" });
        await expect(card).toBeVisible();
        await card.getByRole("button", { name: "Отменить" }).click();
        await expect(page.locator("article").filter({ hasText: "E2E Гость" })).toHaveCount(0);
    } finally {
        await request.delete(`/api/event-types/${eventType.id}`);
    }
});
