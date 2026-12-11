/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Create CubeCommodityPricesPage OLAP management page using ResourceCrudPage
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Make CubeCommodityPricesPage read-only (remove Create, Update, Amend, and Delete functionality)
import { ResourceCrudPage } from '@/components/ui/ResourceCrudPage';
import { cubeCommodityPricesHooks } from '../hooks/useCubeCommodityPrices';
import type { CubeCommodityPrice } from '../types/cubeCommodityPrices.types';

export function CubeCommodityPricesPage() {
  return (
    <ResourceCrudPage<CubeCommodityPrice>
      title="Cube Commodity Prices"
      description="View OLAP monthly commodity prices cube"
      endpointLabel="/api/v1/cube-commodity-prices"
      backendHostLabel="localhost:8081"
      readOnly
      getId={(row) => `${row.year_month}-${row.region_sk}-${row.commodity_sk}`}
      columns={[
        { key: 'year_month', header: 'Year-Month', render: (r) => <strong>{r.year_month}</strong> },
        { key: 'region_name', header: 'Region', render: (r) => r.region_name || `#${r.region_sk}` },
        { key: 'commodity_name', header: 'Commodity', render: (r) => r.commodity_name || `#${r.commodity_sk}` },
        { key: 'avg_price', header: 'Avg Price', render: (r) => r.avg_price },
        { key: 'min_price', header: 'Min Price', render: (r) => r.min_price },
        { key: 'max_price', header: 'Max Price', render: (r) => r.max_price },
        { key: 'response_total', header: 'Responses', render: (r) => r.response_total },
      ]}
      listQuery={cubeCommodityPricesHooks.useList()}
    />
  );
}
