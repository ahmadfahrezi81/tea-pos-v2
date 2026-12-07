import { useT } from "@tea-pos/i18n/react";

import type { Tab } from "./routes";

interface MobileFooterNavProps {
    tabs: Tab[];
    currentPath: string;
    onTabClick: (path: string) => void;
}

export function MobileFooterNav({ tabs, currentPath, onTabClick }: MobileFooterNavProps) {
    const t = useT();
    return (
        <nav className="tab-bar bg-white border-t border-gray-200">
            <div className="flex p-1">
                {tabs.map((tab) => {
                    const Icon = tab.icon;
                    const isActive = tab.matchPaths.includes(currentPath);
                    return (
                        <button
                            key={tab.path}
                            onClick={() => (tab.onPress ? tab.onPress() : onTabClick(tab.path))}
                            className={`flex-1 min-w-0 py-3 px-1 pb-2 flex flex-col items-center space-y-1 relative active:scale-[0.98] ${
                                isActive
                                    ? "text-brand bg-brand/5 rounded-2xl"
                                    : "text-gray-600 hover:text-brand"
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
