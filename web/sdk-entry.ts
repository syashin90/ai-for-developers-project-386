import { client } from "./sdk/client.gen";
import { bookingsCreate, eventTypesAvailability } from "./sdk";

// The generated client is configured for the OpenAPI input URL; in the
// browser it must talk to the current origin instead.
client.setConfig({ baseUrl: window.location.origin });

export { client, bookingsCreate, eventTypesAvailability };
