/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 09.12.2026
/// Updated Desc : Create sidebar admin layout with go-survey-icon.webp brand header and navigation groups
/// Updated By : alfarizi.indonesia@gmail.com
/// Updated Date : 11.12.2026
/// Updated Desc : Add Educations and Incomes sub-menus under Master Reference navigation group
import { NavLink, Outlet } from 'react-router-dom';
import goSurveyIcon from '@/assets/image/go-survey-icon.webp';
import {
  BarChart3,
  ClipboardList,
  GraduationCap,
  HelpCircle,
  MapPin,
  MessageSquareText,
  Package,
  Receipt,
  ShieldCheck,
  Users,
  Wallet,
} from 'lucide-react';

const navGroups = [
  {
    label: 'Administration',
    items: [{ to: '/auth', label: 'Auth Users', icon: ShieldCheck }],
  },
  {
    label: 'Master Reference',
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
    label: 'Overview (OLAP)',
    items: [{ to: '/analytics', label: 'Analytics', icon: BarChart3 }],
  },
];

export function AppLayout() {
  return (
    <div className="app-shell">
      <aside className="sidebar">
        <div className="sidebar-brand">
          <div className="sidebar-brand-row">
            <img src={goSurveyIcon} alt="Go-Survey logo" className="sidebar-brand-icon" />
          </div>
        </div>

        <nav aria-label="Main navigation">
          {navGroups.map((group) => (
            <div key={group.label}>
              <div className="sidebar-section">{group.label}</div>
              {group.items.map(({ to, label, icon: Icon }) => (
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
          ))}
        </nav>
      </aside>

      <div className="main-area">
        <main className="content">
          <Outlet />
        </main>
      </div>
    </div>
  );
}
