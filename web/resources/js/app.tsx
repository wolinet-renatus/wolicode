// Author: Renatus Bernardo, Wolinet AI
import '../css/app.css';
import './bootstrap';
import './lib/ziggy';

import { createInertiaApp } from '@inertiajs/react';
import { resolvePageComponent } from 'laravel-vite-plugin/inertia-helpers';
import { createRoot } from 'react-dom/client';
import type { ComponentType, ReactNode } from 'react';
import { ThemeProvider } from '@/contexts/ThemeContext';
import { LanguageProvider } from '@/contexts/LanguageContext';
import CookieConsentBanner from '@/components/CookieConsentBanner';
import { ReCaptchaProvider } from '@/components/Auth/ReCaptchaProvider';
import ImpersonationBanner from '@/components/ImpersonationBanner';

const appName = import.meta.env.VITE_APP_NAME || 'Webby';

function AppWrapper({ children }: { children: ReactNode }) {
    return (
        <LanguageProvider>
            <ReCaptchaProvider>
                <ImpersonationBanner />
                {children}
                <CookieConsentBanner />
            </ReCaptchaProvider>
        </LanguageProvider>
    );
}

void createInertiaApp({
    title: (title) => `${title} - ${appName}`,
    resolve: (name) =>
        resolvePageComponent(
            `./pages/${name}.tsx`,
            import.meta.glob(['./pages/**/*.tsx', '!./pages/**/*.test.tsx']),
        ) as Promise<ComponentType>,
    setup({ el, App, props }) {
        createRoot(el).render(
            <ThemeProvider>
                <App {...props}>
                    {({ Component, props: pageProps }) => (
                        <AppWrapper>
                            <Component {...pageProps} />
                        </AppWrapper>
                    )}
                </App>
            </ThemeProvider>,
        );
    },
    progress: {
        color: '#4B5563',
    },
});
