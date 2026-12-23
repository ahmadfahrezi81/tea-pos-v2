import { api } from "@tea-pos/api-client";
import { leave } from "@tea-pos/api-client/leave";

/** Ends the session, forgets everything saved on the phone, and returns to sign-in. */
export async function signOut() {
    await api.POST("/auth/logout");
    await leave();
}
