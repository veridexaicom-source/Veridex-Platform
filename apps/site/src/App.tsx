import { Navigate, Route, Routes } from 'react-router-dom';
import { HomePage } from './pages/HomePage';
import { PlansPage } from './pages/PlansPage';
import { NotFoundPage } from './pages/NotFoundPage';
import { WebGraphPage } from './pages/WebGraphPage';
import { WebLinkGraphPage } from './pages/WebLinkGraphPage';
import { RoutePreviewPage } from './pages/RoutePreviewPage';

export function App() {
  return (
    <Routes>
      <Route path="/" element={<HomePage />} />
      <Route path="/plans" element={<PlansPage />} />
      <Route path="/site-map" element={<WebGraphPage />} />
      <Route path="/web-graph" element={<WebLinkGraphPage />} />
      <Route path="/site-map/preview/:surfaceId/:routeIndex" element={<RoutePreviewPage />} />
      <Route path="/404" element={<NotFoundPage />} />
      <Route path="*" element={<Navigate to="/404" replace />} />
    </Routes>
  );
}
