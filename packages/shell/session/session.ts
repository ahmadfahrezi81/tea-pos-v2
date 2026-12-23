import { api } from "@tea-pos/api-client";
import { leave } from "@tea-pos/api-client/leave";

/** Ends the session, forgets everything saved on the phone, and returns to sign-in. */
export async function signOut() {
    const { error, response } = await api.POST("/auth/logout");
    // Still signed in: say so rather than leave a session behind.
    if (error && response.status !== 401) throw error;
    await leave();
}
