/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Configure client-side routes for Analytics and all 8 OLTP resource pages
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Register /educations and /incomes routes for ref_educations and ref_incomes screens
import { Navigate, Route, Routes } from 'react-router-dom';
import { AppLayout } from '@/components/layout/AppLayout';
import { AnalyticsPage } from '@/features/analytics/pages/AnalyticsPage';
import { AuthUsersPage } from '@/features/auth/pages/AuthUsersPage';
import { CommoditiesPage } from '@/features/commodities/pages/CommoditiesPage';
import { EducationsPage } from '@/features/educations/pages/EducationsPage';
import { ExpensesPage } from '@/features/expenses/pages/ExpensesPage';
import { IncomesPage } from '@/features/incomes/pages/IncomesPage';
import { QuestionnairesPage } from '@/features/questionnaires/pages/QuestionnairesPage';
import { QuestionsPage } from '@/features/questions/pages/QuestionsPage';
import { RegionsPage } from '@/features/regions/pages/RegionsPage';
import { RespondentsPage } from '@/features/respondents/pages/RespondentsPage';
import { ResponsesPage } from '@/features/responses/pages/ResponsesPage';

export function AppRoutes() {
  return (
    <Routes>
      <Route element={<AppLayout />}>
        <Route path="/" element={<Navigate to="/analytics" replace />} />
        <Route path="/analytics" element={<AnalyticsPage />} />
        <Route path="/auth" element={<AuthUsersPage />} />
        <Route path="/commodities" element={<CommoditiesPage />} />
        <Route path="/educations" element={<EducationsPage />} />
        <Route path="/expenses" element={<ExpensesPage />} />
        <Route path="/incomes" element={<IncomesPage />} />
        <Route path="/questionnaires" element={<QuestionnairesPage />} />
        <Route path="/questions" element={<QuestionsPage />} />
        <Route path="/regions" element={<RegionsPage />} />
        <Route path="/respondents" element={<RespondentsPage />} />
        <Route path="/responses" element={<ResponsesPage />} />
        <Route path="*" element={<Navigate to="/analytics" replace />} />
      </Route>
    </Routes>
  );
}
