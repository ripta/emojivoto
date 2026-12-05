import { createRoot } from 'react-dom/client';
import { BrowserRouter, Route, Routes } from 'react-router';
import Vote from './components/Vote.jsx';
import Leaderboard from './components/Leaderboard.jsx';
import '../css/grid.css';
import '../css/styles.css';

createRoot(document.getElementById('main')).render(
  <BrowserRouter>
    <div>
      <div className="main-content">
        <Routes>
          <Route path="/" element={<Vote />} />
          <Route path="/leaderboard" element={<Leaderboard />} />
        </Routes>
      </div>
    </div>
  </BrowserRouter>
);
