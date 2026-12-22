import React from 'react';
import { BrowserRouter } from 'react-router-dom';
import { AuthProvider } from './context/AuthContext';
import { NotificationProvider } from './context/NotificationContext';
import { AppRoutes } from './routes/AppRoutes';
import { ToastContainer } from './components/common/Toast';

export const App: React.FC = () => {
  return (
    <BrowserRouter basename="/owners">
      <NotificationProvider>
        <AuthProvider>
          <AppRoutes />
          <ToastContainer />
        </AuthProvider>
      </NotificationProvider>
    </BrowserRouter>
  );
};

export default App;
