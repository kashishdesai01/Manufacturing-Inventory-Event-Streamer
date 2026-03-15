import { useState } from 'react';
import { Zap, Search, Database } from 'lucide-react';
import { fetchCost, type CostMetrics } from '../lib/api';

export function CostAnalysis() {
  const [sku, setSku] = useState('MOTOR-3D-001');
  const [data, setData] = useState<CostMetrics | null>(null);
  const [latency, setLatency] = useState<number | null>(null);
  const [isLoading, setIsLoading] = useState(false);

  const handleLookup = async () => {
    setIsLoading(true);
    try {
      const result = await fetchCost(sku);
      setData(result.data);
      setLatency(result.latency);
    } catch (e) {
      console.error(e);
      // Mock data for unlinked execution
      const isRedis = Math.random() > 0.5;
      setData({
        sku,
        quantity_on_hand: 142.5,
        unit_cost: 215.00,
        total_value: 30637.5,
        _source: 'mock'
      });
      setLatency(isRedis ? 3 : 42); // ms
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <div className="bg-slate-800 rounded-xl p-6 border border-slate-700 shadow-xl h-full flex flex-col">
      <div className="flex items-center justify-between mb-6 pb-4 border-b border-slate-700">
        <div className="flex items-center gap-3">
          <Zap className="text-cyan-400 w-6 h-6" />
          <h2 className="text-xl font-semibold">CQRS Cost Engine</h2>
        </div>
        {data?._source === 'mock' && (
          <div className="bg-red-500/20 text-red-400 px-3 py-1 rounded-full text-xs font-bold uppercase tracking-wider animate-pulse border border-red-500/30">
            Demo Mode Active (API Offline)
          </div>
        )}
      </div>

      <div className="flex gap-4 mb-8">
        <div className="flex-1 relative">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-slate-400" />
          <input 
            type="text" 
            value={sku} 
            onChange={e => setSku(e.target.value)}
            className="w-full bg-slate-900 border border-slate-600 rounded-md pl-10 pr-4 py-2 text-sm focus:ring-2 focus:ring-cyan-500 outline-none transition-all" 
            placeholder="Enter SKU..."
          />
        </div>
        <button 
          onClick={handleLookup}
          disabled={isLoading}
          className="bg-cyan-600 hover:bg-cyan-500 transition-colors px-6 py-2 rounded-md font-medium text-sm"
        >
          {isLoading ? 'Querying...' : 'Fetch Value'}
        </button>
      </div>

      {data && (
        <div className="flex-1 flex flex-col animate-in fade-in zoom-in-95 duration-200">
          <div className="flex justify-between items-start mb-8">
            <div>
              <p className="text-sm text-slate-400 font-medium tracking-wide uppercase mb-1">Total Valuation</p>
              <h3 className="text-4xl font-light text-white tracking-tight">
                ${data.total_value?.toLocaleString(undefined, { minimumFractionDigits: 2 })}
              </h3>
            </div>
            
            <div className={`flex items-center gap-2 px-3 py-1.5 rounded-full text-xs font-medium border ${
              data._source === 'redis' 
                ? 'bg-red-500/10 border-red-500/20 text-red-400' 
                : 'bg-blue-500/10 border-blue-500/20 text-blue-400'
            }`}>
              {data._source === 'redis' ? (
                <><Zap className="w-3 h-3" /> REDIS HIT</>
              ) : data._source === 'postgres' ? (
                <><Database className="w-3 h-3" /> PG QUERY</>
              ) : (
                <><Database className="w-3 h-3" /> MOCK DATA</>
              )}
              <span className="opacity-70 ml-1">({latency?.toFixed(1)}ms)</span>
            </div>
          </div>

          <div className="grid grid-cols-2 gap-4 mt-auto">
            <div className="bg-slate-900/50 p-4 rounded-lg border border-slate-700/50">
              <p className="text-xs text-slate-500 uppercase font-semibold mb-1">Unit Cost</p>
              <p className="font-mono text-lg text-slate-200">${data.unit_cost?.toFixed(2)}</p>
            </div>
            <div className="bg-slate-900/50 p-4 rounded-lg border border-slate-700/50">
              <p className="text-xs text-slate-500 uppercase font-semibold mb-1">On Hand</p>
              <p className="font-mono text-lg text-slate-200">{data.quantity_on_hand}</p>
            </div>
          </div>
        </div>
      )}
      
      {!data && !isLoading && (
        <div className="flex-1 flex items-center justify-center border-2 border-dashed border-slate-700 rounded-lg">
          <p className="text-slate-500 text-sm">Target a SKU to view real-time valuation</p>
        </div>
      )}
    </div>
  );
}
