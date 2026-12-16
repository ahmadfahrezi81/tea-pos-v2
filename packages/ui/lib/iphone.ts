/** An iPhone or iPad (an iPad says it is a Mac, but has touch). */
export const iPhone = () =>
    /iP(hone|od|ad)/.test(navigator.userAgent) ||
    (/Macintosh/.test(navigator.userAgent) && navigator.maxTouchPoints > 1);
