import { useT } from "@tea-pos/i18n/react";

import type { Tab } from "./routes";

interface MobileFooterNavProps {
    tabs: Tab[];
    currentPath: string;
    onTabClick: (path: string) => void;
}

export function MobileFooterNav({ tabs, currentPath, onTabClick }: MobileFooterNavProps) {
    const t = useT();
    const active = tabs.findIndex((tab) => tab.matchPaths.includes(currentPath));
    return (
        <nav className="tab-bar bg-white border-t border-gray-200">
            <div className="relative flex p-1">
                {active >= 0 && (
                    <span
                        aria-hidden
                        className="absolute inset-y-1 left-1 rounded-2xl bg-brand/5 transition-transform duration-[280ms] ease-drawer motion-reduce:transition-none"
                        style={{
                            width: `calc((100% - 0.5rem) / ${tabs.length})`,
                            transform: `translateX(${active * 100}%)`,
                        }}
                    />
                )}
                {tabs.map((tab, i) => {
                    const Icon = tab.icon;
                    return (
                        <button
                            key={tab.path}
                            onClick={() => onTabClick(tab.path)}
                            className={`tab-item flex-1 min-w-0 py-3 px-1 pb-2 flex flex-col items-center space-y-1 relative transition-colors duration-200 active:scale-[0.98] ${
                                i === active ? "text-brand" : "text-gray-600 hover:text-brand"
                            }`}
                        >
                            <span className="relative">
                                <Icon size={26} strokeWidth={2.2} />
                                {!!tab.badge && (
                                    <span className="absolute -top-1.5 left-4 min-w-[18px] h-[18px] px-1 rounded-full bg-red-500 text-white text-[11px] font-bold leading-[18px] text-center">
                                        {tab.badge > 99 ? "99+" : tab.badge}
                                    </span>
                                )}
                            </span>
                            <span className="max-w-full truncate text-[11px] font-medium tracking-wide">
                                {t(tab.labelKey)}
                            </span>
                        </button>
                    );
                })}
            </div>
        </nav>
    );
}
