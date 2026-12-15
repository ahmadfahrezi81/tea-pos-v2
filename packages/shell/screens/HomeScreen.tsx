import { useMe } from "@tea-pos/api-client/me";
import { Navigate, Outlet, useNavigate } from "@tanstack/react-router";
import { useEffect } from "react";

import { useTenant } from "../session/tenant";

/** Where `/` goes: the user's tenant, the last one used, else the first. In none, the shell shows their join code. */
export function GoToTenant() {
    const me = useMe().data;
    const navigate = useNavigate();
    const slug = me && (me.tenants.find((x) => x.slug === lastTenant()) ?? me.tenants[0])?.slug;
    useEffect(() => {
        if (slug) void navigate({ to: "/$tenant", params: { tenant: slug }, replace: true });
    }, [slug, navigate]);
    return null;
}

/** Guards `/<tenant>/…`: a slug that is not one of the user's goes to their own. */
export function TenantGuard() {
    const me = useMe().data;
    const tenant = useTenant()?.tenant;
    useEffect(() => {
        if (tenant) rememberTenant(tenant.slug);
    }, [tenant]);
    if (!me) return null;
    if (!tenant) return <Navigate to="/" replace />;
    return <Outlet />;
}

const TENANT_KEY = "tea-pos:tenant";
const lastTenant = () => {
    try {
        return localStorage.getItem(TENANT_KEY);
    } catch {
        return null;
    }
};
const rememberTenant = (slug: string) => {
    try {
        localStorage.setItem(TENANT_KEY, slug);
    } catch {
        // The first tenant opens instead.
    }
};
