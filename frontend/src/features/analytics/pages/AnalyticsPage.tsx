/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create OLAP Analytics overview page referencing survey-olap.db cubes
import { Link } from 'react-router-dom';

const olapModules = [
  {
    title: 'Commodity Prices Cube',
    table: 'cube_commodity_prices',
    description:
      'Monthly average, min, and max commodity prices sliced by region and commodity (REAL measures).',
    link: '/commodities',
    linkLabel: 'Manage Commodities',
  },
  {
    title: 'Expense Transactions Cube',
    table: 'cube_expense_transactions',
    description:
      'Monthly average, min, and max household expenses sliced by region, expense category, gender, education, and income.',
    link: '/expenses',
    linkLabel: 'Manage Expenses',
  },
  {
    title: 'Survey Responses (OLTP)',
    table: 'responses',
    description:
      'Operational survey answers feeding fact_commodity_prices and fact_expense_transactions via audit_log CDC.',
    link: '/responses',
    linkLabel: 'Manage Responses',
  },
  {
    title: 'Respondents & Regions',
    table: 'respondents / regions',
    description:
      'Demographic master records powering SCD Type 2 dimensions (dim_respondent and dim_region).',
    link: '/respondents',
    linkLabel: 'Manage Respondents',
  },
];

export function AnalyticsPage() {
  return (
    <div>
      <div className="page-header">
        <div>
          <h2>Analytics (OLAP)</h2>
          <p>
            Ready to connect to <code>database/survey-olap.db</code> cubes and Go analytics
            endpoints.
          </p>
        </div>
      </div>

      <div className="alert alert-info">
        <strong>Architecture ready:</strong> All 8 OLTP management screens are wired to{' '}
        <code>/api/v1/*</code> via <code>BaseCrudService</code>. Once your Go backend exposes OLAP
        cube endpoints (e.g. <code>/api/v1/olap/commodity-prices</code>), add an{' '}
        <code>analytics.service.ts</code> and chart widgets directly in{' '}
        <code>src/features/analytics/</code>.
      </div>

      <div className="grid-cards">
        {olapModules.map((mod) => (
          <div key={mod.table} className="stat-card">
            <h3>{mod.title}</h3>
            <p style={{ marginBottom: 10 }}>
              <code>{mod.table}</code>
            </p>
            <p style={{ marginBottom: 14 }}>{mod.description}</p>
            <Link to={mod.link} className="btn btn-secondary btn-sm" style={{ textDecoration: 'none' }}>
              {mod.linkLabel}
            </Link>
          </div>
        ))}
      </div>
    </div>
  );
}
