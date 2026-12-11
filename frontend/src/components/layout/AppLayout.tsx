/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create sidebar admin layout with go-survey-icon.webp brand header and navigation groups
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Add Educations and Incomes sub-menus under Master Reference navigation group
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Make sidebar groups collapsible, rename Master Reference to Master Reference (OLTP), and add Cube Reference (OLAP) group with all 10 OLAP screens
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Rename Overview (OLAP) to Cube Report (OLAP), add Cube ETL (OLAP) before Cube Reference (OLAP), and set sidebar menus collapsed by default
import { useState } from 'react';
import { NavLink, Outlet } from 'react-router-dom';
import goSurveyIcon from '@/assets/image/go-survey-icon.webp';
import type { LucideIcon } from 'lucide-react';
import {
  BarChart3,
  Box,
  Calendar,
  ChevronDown,
  ChevronRight,
  ClipboardList,
  Database,
  GraduationCap,
  HelpCircle,
  Layers,
  MapPin,
  MessageSquareText,
  Package,
  Receipt,
  ShieldCheck,
  Table2,
  UserCheck,
  Users,
  Wallet,
} from 'lucide-react';

type NavItem = {
  to: string;
  label: string;
  icon: LucideIcon;
};

type NavGroup = {
  label: string;
  items: NavItem[];
};

const navGroups: NavGroup[] = [
  {
    label: 'Administration',
    items: [{ to: '/auth', label: 'Auth Users', icon: ShieldCheck }],
  },
  {
    label: 'Master Reference (OLTP)',
    items: [
      { to: '/commodities', label: 'Commodities', icon: Package },
      { to: '/expenses', label: 'Expenses', icon: Receipt },
      { to: '/regions', label: 'Regions', icon: MapPin },
      { to: '/educations', label: 'Educations', icon: GraduationCap },
      { to: '/incomes', label: 'Incomes', icon: Wallet },
    ],
  },
  {
    label: 'Survey Data (OLTP)',
    items: [
      { to: '/questionnaires', label: 'Questionnaires', icon: ClipboardList },
      { to: '/questions', label: 'Questions', icon: HelpCircle },
      { to: '/respondents', label: 'Respondents', icon: Users },
      { to: '/responses', label: 'Responses', icon: MessageSquareText },
    ],
  },
  {
    label: 'Cube ETL (OLAP)',
    items: [],
  },
  {
    label: 'Cube Reference (OLAP)',
    items: [
      { to: '/olap/dim-commodity', label: 'Dim Commodity', icon: Package },
      { to: '/olap/dim-date', label: 'Dim Date', icon: Calendar },
      { to: '/olap/dim-demographic', label: 'Dim Demographic', icon: UserCheck },
      { to: '/olap/dim-expense', label: 'Dim Expense', icon: Receipt },
      { to: '/olap/dim-region', label: 'Dim Region', icon: MapPin },
      { to: '/olap/dim-respondent', label: 'Dim Respondent', icon: Users },
      { to: '/olap/fact-commodity-prices', label: 'Fact Commodity Prices', icon: Table2 },
      { to: '/olap/fact-expense-transactions', label: 'Fact Expense Tx', icon: Database },
      { to: '/olap/cube-commodity-prices', label: 'Cube Commodity Prices', icon: Box },
      { to: '/olap/cube-expense-transactions', label: 'Cube Expense Tx', icon: Layers },
    ],
  },
  {
    label: 'Cube Report (OLAP)',
    items: [{ to: '/analytics', label: 'Analytics', icon: BarChart3 }],
  },
];

export function AppLayout() {
  const [openGroups, setOpenGroups] = useState<Record<string, boolean>>(() =>
    Object.fromEntries(navGroups.map((g) => [g.label, false])),
  );

  const toggleGroup = (label: string) => {
    setOpenGroups((prev) => ({ ...prev, [label]: !prev[label] }));
  };

  return (
    <div className="app-shell">
      <aside className="sidebar">
        <div className="sidebar-brand">
          <div className="sidebar-brand-row">
            <img src={goSurveyIcon} alt="Go-Survey logo" className="sidebar-brand-icon" />
            <div>
              <h1>Go-Survey</h1>
              <p>OLTP &amp; OLAP Admin Console</p>
            </div>
          </div>
        </div>

        <nav aria-label="Main navigation">
          {navGroups.map((group) => {
            const isOpen = openGroups[group.label] ?? false;
            return (
              <div key={group.label}>
                <button
                  type="button"
                  className="sidebar-section-btn"
                  aria-expanded={isOpen}
                  onClick={() => toggleGroup(group.label)}
                >
                  <span>{group.label}</span>
                  {isOpen ? <ChevronDown size={14} /> : <ChevronRight size={14} />}
                </button>
                {isOpen &&
                  group.items.map(({ to, label, icon: Icon }) => (
                    <NavLink
                      key={to}
                      to={to}
                      className={({ isActive }) => `nav-link${isActive ? ' active' : ''}`}
                    >
                      <Icon size={16} />
                      <span>{label}</span>
                    </NavLink>
                  ))}
              </div>
            );
          })}
        </nav>
      </aside>

      <div className="main-area">
        <header className="topbar">
          <span className="topbar-title">Survey Management Portal</span>
          <span className="topbar-meta">Backend API : OLTP (8080) • OLAP (8081)</span>
        </header>

        <main className="content">
          <Outlet />
        </main>
      </div>
    </div>
  );
}
