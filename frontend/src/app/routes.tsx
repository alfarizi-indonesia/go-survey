/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Configure client-side routes for Analytics and all 8 OLTP resource pages
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Register /educations and /incomes routes for ref_educations and ref_incomes screens
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Register all 10 OLAP routes under /olap/* for dim_*, fact_*, and cube_* screens
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 15.12.2026
/// Updated Desc : Register /audit-logs route for read-only OLTP audit_logs page
import { Navigate, Route, Routes } from 'react-router-dom';
import { AppLayout } from '@/components/layout/AppLayout';
import { AnalyticsPage } from '@/features/analytics/pages/AnalyticsPage';
import { AuditLogsPage } from '@/features/audit-logs/pages/AuditLogsPage';
import { AuthUsersPage } from '@/features/auth/pages/AuthUsersPage';
import { CommoditiesPage } from '@/features/commodities/pages/CommoditiesPage';
import { CubeCommodityPricesPage } from '@/features/cube-commodity-prices/pages/CubeCommodityPricesPage';
import { CubeExpenseTransactionsPage } from '@/features/cube-expense-transactions/pages/CubeExpenseTransactionsPage';
import { DimCommodityPage } from '@/features/dim-commodity/pages/DimCommodityPage';
import { DimDatePage } from '@/features/dim-date/pages/DimDatePage';
import { DimDemographicPage } from '@/features/dim-demographic/pages/DimDemographicPage';
import { DimExpensePage } from '@/features/dim-expense/pages/DimExpensePage';
import { DimRegionPage } from '@/features/dim-region/pages/DimRegionPage';
import { DimRespondentPage } from '@/features/dim-respondent/pages/DimRespondentPage';
import { EducationsPage } from '@/features/educations/pages/EducationsPage';
import { ExpensesPage } from '@/features/expenses/pages/ExpensesPage';
import { FactCommodityPricesPage } from '@/features/fact-commodity-prices/pages/FactCommodityPricesPage';
import { FactExpenseTransactionsPage } from '@/features/fact-expense-transactions/pages/FactExpenseTransactionsPage';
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
        <Route path="/audit-logs" element={<AuditLogsPage />} />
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
        <Route path="/olap/dim-commodity" element={<DimCommodityPage />} />
        <Route path="/olap/dim-date" element={<DimDatePage />} />
        <Route path="/olap/dim-demographic" element={<DimDemographicPage />} />
        <Route path="/olap/dim-expense" element={<DimExpensePage />} />
        <Route path="/olap/dim-region" element={<DimRegionPage />} />
        <Route path="/olap/dim-respondent" element={<DimRespondentPage />} />
        <Route path="/olap/fact-commodity-prices" element={<FactCommodityPricesPage />} />
        <Route path="/olap/fact-expense-transactions" element={<FactExpenseTransactionsPage />} />
        <Route path="/olap/cube-commodity-prices" element={<CubeCommodityPricesPage />} />
        <Route path="/olap/cube-expense-transactions" element={<CubeExpenseTransactionsPage />} />
        <Route path="*" element={<Navigate to="/analytics" replace />} />
      </Route>
    </Routes>
  );
}
