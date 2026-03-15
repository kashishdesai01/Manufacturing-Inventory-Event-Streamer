import { InventoryStream } from './components/InventoryStream';
import { CostAnalysis } from './components/CostAnalysis';
import { Settings, LayoutGrid } from 'lucide-react';

function App() {
  return (
    <div className="min-h-screen bg-slate-950 text-slate-100 p-8 font-sans selection:bg-cyan-500/30">
      <header className="max-w-7xl mx-auto flex items-center justify-between mb-12">
        <div className="flex items-center gap-4">
          <div className="bg-gradient-to-tr from-cyan-500 to-blue-600 p-2.5 rounded-xl shadow-lg shadow-cyan-500/20">
            <LayoutGrid className="w-6 h-6 text-white" />
          </div>
          <div>
            <h1 className="text-2xl font-bold tracking-tight text-white">Manufacturing Control</h1>
            <p className="text-sm text-slate-400 font-medium tracking-wide">TESLA EVENT STREAMER ARCHITECTURE</p>
          </div>
        </div>
        
        <div className="flex items-center gap-4 bg-slate-900 px-4 py-2 rounded-full border border-slate-800">
          <div className="flex items-center gap-2">
            <div className="w-2 h-2 rounded-full bg-emerald-500 animate-pulse" />
            <span className="text-xs font-semibold text-emerald-400 tracking-wider">SYSTEM ONLINE</span>
          </div>
          <div className="w-px h-4 bg-slate-700" />
          <button className="text-slate-400 hover:text-white transition-colors">
            <Settings className="w-4 h-4" />
          </button>
        </div>
      </header>

      <main className="max-w-7xl mx-auto">
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-8">
          <InventoryStream />
          <CostAnalysis />
        </div>
        
        <div className="mt-8 bg-slate-900/50 border border-slate-800 rounded-xl p-6 text-sm text-slate-400">
          <h3 className="text-slate-200 font-semibold mb-2">Architecture Primer</h3>
          <p className="leading-relaxed">
            This dashboard interfaces directly with a Go API cluster (`:8080`). All inventory mutations (Receiving/Consuming) publish events to an 
            <strong> Apache Kafka</strong> cluster. A background Consumer Worker independently updates materialized views in <strong>PostgreSQL</strong> 
            (CQRS) while actively invalidating hot <strong>Redis</strong> caches. Querying the Cost Engine above demonstrates the Cache-Aside pattern.
          </p>
        </div>
      </main>
    </div>
  );
}

export default App;
