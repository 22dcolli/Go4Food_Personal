/* File contains routing information to switch between pages */
import { Routes, Route, Navigate } from 'react-router-dom';
import HomePage from './pages/HomePage';
import ProfilePage from './pages/Profile/ProfilePage';
import DisclaimerPage from './pages/Disclaimer/DisclaimerPage';
import ContactPage from './pages/Contacts/ContactPage';
import FavoritesPage from './pages/Favorites/FavoritesPage';
import ListPage from './pages/ListPage';
import ResultsPage from './pages/ResultsPage';

function App() {
  return (
    <Routes>
      <Route path="/" element={<Navigate to="/home" replace />} />
      <Route path="/home" element={<HomePage />} />
      <Route path="/results" element={<ResultsPage />} />
      <Route path="/profile" element={<ProfilePage />} />
      <Route path="/disclaimer" element={<DisclaimerPage />} />
      <Route path="/contact" element={<ContactPage />} />
      <Route path="/favorites" element={<FavoritesPage />} />
      <Route path="/list" element={<ListPage />} />
    </Routes>
  );
}

export default App;