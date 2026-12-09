import { defineApp } from "@tea-pos/config/app";

export default defineApp({
    id: "center",
    port: 5175,
    name: "Tea-Center",
    shortName: "Tea-Center",
    description: "Tea-Center by Lykos Tech: cooking, stock and cash at the Center.",
    // green-700: dark green, as the icon
    brand: "oklch(0.527 0.154 150.069)",
    signIn: {
        logo: "/icons/icon-192x192.png",
        titleKey: "signIn.centerTitle",
        subtitleKey: "signIn.centerSub",
    },
    // The Center's people read Indonesian first.
    locales: ["id", "en"],
    stores: "all",
});
