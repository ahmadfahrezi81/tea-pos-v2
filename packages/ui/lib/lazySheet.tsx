import { useEffect, useState, type ComponentType } from "react";

/**
 * A sheet kept off the first screen (task 092): fetched once the phone is idle after start, so the
 * first open neither waits nor needs the network; mounted on its first `open` and kept, so it can
 * slide away. A failed fetch is tried again on the next open.
 */
export function lazySheet<P extends { open: boolean }>(load: () => Promise<ComponentType<P>>) {
    let view: ComponentType<P> | null = null;
    let loading: Promise<ComponentType<P> | null> | null = null;
    const preload = () =>
        (loading ??= load().then(
            (v) => (view = v),
            () => (loading = null),
        ));
    if (typeof window !== "undefined") {
        const idle = window.requestIdleCallback ?? ((fn: () => void) => setTimeout(fn, 2000));
        idle(() => void preload());
    }
    return function LazySheet(props: P) {
        const [opened, setOpened] = useState(props.open);
        const [View, setView] = useState(() => view);
        if (props.open && !opened) setOpened(true);
        useEffect(() => {
            if (props.open && !View) void preload().then((v) => v && setView(() => v));
        }, [props.open, View]);
        return opened && View ? <View {...props} /> : null;
    };
}
