import {
  Link,
  Outlet,
  RouterProvider,
  createRootRoute,
  createRoute,
  createRouter,
} from '@tanstack/react-router';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { DashboardPage } from './pages/Dashboard';
import { LanguagePage } from './pages/Language';
import { ComparePage } from './pages/Compare';
import { VacancyDetailPage } from './pages/VacancyDetail';
import { VacanciesPage } from './pages/Vacancies';
import { MarketPage } from './pages/Market';
import { VacanciesArchivePage } from './pages/VacanciesArchive';

const queryClient = new QueryClient();

const navLink =
  'rounded-lg px-3 py-2 text-sm font-medium text-zinc-600 transition hover:bg-zinc-100 hover:text-zinc-900';

const rootRoute = createRootRoute({
  component: () => (
    <div className="relative min-h-screen">
      <div
        className="pointer-events-none fixed inset-0 -z-10 bg-[radial-gradient(ellipse_85%_55%_at_50%_-15%,rgba(56,189,248,0.14),transparent)]"
        aria-hidden
      />
      <div
        className="pointer-events-none fixed inset-0 -z-10 bg-[radial-gradient(ellipse_55%_45%_at_100%_40%,rgba(167,139,250,0.10),transparent)]"
        aria-hidden
      />
      <header className="sticky top-0 z-10 border-b border-zinc-200/90 bg-white/85 backdrop-blur-md shadow-sm shadow-zinc-200/50">
        <div className="mx-auto flex max-w-[90rem] flex-wrap items-center justify-between gap-4 px-4 py-3">
          <Link to="/" className="text-lg font-semibold tracking-tight text-zinc-900 no-underline">
            Vacancy trends
          </Link>
          <nav className="flex flex-wrap gap-1">
            <Link to="/" className={navLink} activeProps={{ className: `${navLink} bg-sky-100 text-sky-900` }}>
              Языки
            </Link>
            <Link
              to="/market"
              className={navLink}
              activeProps={{ className: `${navLink} bg-sky-100 text-sky-900` }}
            >
              Обзор рынка
            </Link>
            <Link
              to="/compare"
              className={navLink}
              activeProps={{ className: `${navLink} bg-sky-100 text-sky-900` }}
            >
              Сравнение
            </Link>
            <Link
              to="/vacancies"
              className={navLink}
              activeOptions={{ exact: true }}
              activeProps={{ className: `${navLink} bg-sky-100 text-sky-900` }}
            >
              Вакансии
            </Link>
            <Link
              to="/vacancies/archive"
              className={navLink}
              activeProps={{ className: `${navLink} bg-sky-100 text-sky-900` }}
            >
              Архив
            </Link>
          </nav>
        </div>
      </header>
      <main className="mx-auto max-w-[90rem] px-4 py-10">
        <Outlet />
      </main>
    </div>
  ),
});

const indexRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/',
  component: DashboardPage,
});

const languageRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/language/$code',
  component: LanguagePage,
});

const marketRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/market',
  component: MarketPage,
});

const compareRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/compare',
  component: ComparePage,
});

const vacanciesRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/vacancies',
  component: VacanciesPage,
});

const vacanciesArchiveRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/vacancies/archive',
  component: VacanciesArchivePage,
});

const vacancyDetailRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/vacancies/$source/$externalId',
  component: VacancyDetailPage,
});

const routeTree = rootRoute.addChildren([
  indexRoute,
  marketRoute,
  languageRoute,
  compareRoute,
  vacanciesRoute,
  vacanciesArchiveRoute,
  vacancyDetailRoute,
]);

const router = createRouter({ routeTree });

declare module '@tanstack/react-router' {
  interface Register {
    router: typeof router;
  }
}

export function AppRouter() {
  return (
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  );
}
