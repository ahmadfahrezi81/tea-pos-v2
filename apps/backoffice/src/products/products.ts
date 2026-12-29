import { $api, api, type components } from "@tea-pos/api-client";
import { STALE } from "@tea-pos/api-client/query";
import { useSlug } from "@tea-pos/shell/tenant";
import { useApiMutation } from "@tea-pos/shell/useApiMutation";
import { useQueryClient } from "@tanstack/react-query";

export type Product = components["schemas"]["CatalogProduct"];
export type ProductChange = components["schemas"]["CatalogChange"];

/** Every product, sold ones first, with the supply that goes in each. */
export function useCatalog() {
    const tenant = useSlug();
    return $api.useQuery(
        "get",
        "/tenants/{tenant}/catalog",
        { params: { path: { tenant } } },
        { enabled: !!tenant, staleTime: STALE.WARM, meta: { live: ["product", "supply"] } },
    );
}

/** Adds a product, or changes the one with this id. */
export function useSaveProduct(id?: string) {
    const tenant = useSlug();
    const queryClient = useQueryClient();
    return useApiMutation<Product, ProductChange>(
        async (body, headers) => {
            const { data, error } = id
                ? await api.PUT("/tenants/{tenant}/catalog/{id}", {
                      params: { path: { tenant, id } },
                      body,
                      headers,
                  })
                : await api.POST("/tenants/{tenant}/catalog", {
                      params: { path: { tenant } },
                      body,
                      headers,
                  });
            if (error) throw error;
            return data;
        },
        {
            onSuccess: () =>
                void queryClient.invalidateQueries({
                    predicate: ({ queryKey }) =>
                        /^\/tenants\/\{tenant\}\/(catalog|supply)/.test(String(queryKey[1] ?? "")),
                }),
        },
    );
}
