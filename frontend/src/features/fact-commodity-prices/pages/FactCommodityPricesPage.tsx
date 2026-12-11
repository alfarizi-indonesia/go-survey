/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create FactCommodityPricesPage OLAP management page using ResourceCrudPage
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Make FactCommodityPricesPage read-only (remove Create, Update, Amend, and Delete functionality)
import { ResourceCrudPage } from '@/components/ui/ResourceCrudPage';
import { factCommodityPricesHooks } from '../hooks/useFactCommodityPrices';
import type { FactCommodityPrice } from '../types/factCommodityPrices.types';

export function FactCommodityPricesPage() {
  return (
    <ResourceCrudPage<FactCommodityPrice>
      title="Fact Commodity Prices"
      description="View OLAP commodity prices fact table"
      endpointLabel="/api/v1/fact-commodity-prices"
      backendHostLabel="localhost:8081"
      readOnly
      getId={(row) => `${row.response_id}-${row.commodity_sk}`}
      columns={[
        { key: 'date_key', header: 'Date Key', render: (r) => r.date_key },
        { key: 'response_id', header: 'Response ID', render: (r) => <strong>{r.response_id}</strong> },
        { key: 'commodity_sk', header: 'Commodity SK', render: (r) => r.commodity_sk },
        { key: 'respondent_sk', header: 'Respondent SK', render: (r) => r.respondent_sk },
        { key: 'region_sk', header: 'Region SK', render: (r) => r.region_sk },
        { key: 'price', header: 'Price', render: (r) => r.price },
        { key: 'response_count', header: 'Count', render: (r) => r.response_count },
      ]}
      listQuery={factCommodityPricesHooks.useList()}
    />
  );
}
