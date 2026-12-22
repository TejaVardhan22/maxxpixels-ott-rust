import React from 'react';
import { BrowserRouter } from 'react-router-dom';
import { AdminAuthProvider } from './context/AdminAuthContext';
import { NotificationProvider } from './context/NotificationContext';
import { AdminRoutes } from './routes/AdminRoutes';

export const App: React.FC = () => {
  return (
    <BrowserRouter basename="/admin">
      <NotificationProvider>
        <AdminAuthProvider>
          <AdminRoutes />
        </AdminAuthProvider>
      </NotificationProvider>
    </BrowserRouter>
  );
};

export default App;
