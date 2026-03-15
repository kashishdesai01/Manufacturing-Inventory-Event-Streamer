import { useState } from 'react';
import { Activity, PlusCircle, MinusCircle } from 'lucide-react';
import { receiveInventory, consumeInventory } from '../lib/api';

export function InventoryStream() {
  const [sku, setSku] = useState('MOTOR-3D-001');
  const [qty, setQty] = useState(10);
  const [isReceiving, setIsReceiving] = useState(false);
  const [events, setEvents] = useState<any[]>([]); // Simulation of the event log

  const handleAction = async (type: 'receive' | 'consume') => {
    setIsReceiving(true);
    try {
      if (type === 'receive') {
        const res = await receiveInventory(sku, qty, 'MANUAL-WEB');
        setEvents(prev => [{ id: res.event_id, type: 'PART_RECEIVED', sku, qty: `+${qty}`, time: new Date().toLocaleTimeString() }, ...prev].slice(0, 5));
      } else {
        const res = await consumeInventory(sku, qty, 'MANUAL-WEB');
        setEvents(prev => [{ id: res.event_id, type: 'PART_CONSUMED', sku, qty: `-${qty}`, time: new Date().toLocaleTimeString() }, ...prev].slice(0, 5));
      }
    } catch (e) {
      console.error(e);
      // Fallback for visualization if API is unreachable
      const delta = type === 'receive' ? `+${qty}` : `-${qty}`;
      setEvents(prev => [{ id: Math.random().toString(36).substr(2, 9), type: `PART_${type.toUpperCase()}`, sku, qty: delta, time: new Date().toLocaleTimeString(), isMock: true }, ...prev].slice(0, 5));
    } finally {
      setIsReceiving(false);
    }
  };

  return (
    <div className="bg-slate-800 rounded-xl p-6 border border-slate-700 shadow-xl">
      <div className="flex items-center justify-between mb-6 pb-4 border-b border-slate-700">
        <div className="flex items-center gap-3">
          <Activity className="text-blue-400 w-6 h-6" />
          <h2 className="text-xl font-semibold">Live Event Stream</h2>
        </div>
        {events.some(e => e.isMock) && (
          <div className="bg-red-500/20 text-red-400 px-3 py-1 rounded-full text-xs font-bold uppercase tracking-wider animate-pulse border border-red-500/30">
            Demo Mode Active (API Offline)
          </div>
        )}
      </div>

      <div className="flex gap-4 mb-8 bg-slate-900/50 p-4 rounded-lg">
        <div className="flex-1">
          <label className="text-xs text-slate-400 font-medium uppercase tracking-wider block mb-2">SKU</label>
          <input 
            type="text" 
            value={sku} 
            onChange={e => setSku(e.target.value)}
            className="w-full bg-slate-800 border border-slate-600 rounded-md px-4 py-2 text-sm focus:ring-2 focus:ring-blue-500 outline-none" 
          />
        </div>
        <div className="w-24">
          <label className="text-xs text-slate-400 font-medium uppercase tracking-wider block mb-2">Qty</label>
          <input 
            type="number" 
            value={qty} 
            onChange={e => setQty(Number(e.target.value))}
            className="w-full bg-slate-800 border border-slate-600 rounded-md px-4 py-2 text-sm focus:ring-2 focus:ring-blue-500 outline-none" 
          />
        </div>
        <div className="flex items-end gap-2">
          <button 
            disabled={isReceiving}
            onClick={() => handleAction('receive')}
            className="bg-green-600 hover:bg-green-500 transition-colors px-4 py-2 rounded-md font-medium text-sm flex items-center gap-2"
          >
            <PlusCircle className="w-4 h-4" /> Receive
          </button>
          <button 
            disabled={isReceiving}
            onClick={() => handleAction('consume')}
            className="bg-amber-600 hover:bg-amber-500 transition-colors px-4 py-2 rounded-md font-medium text-sm flex items-center gap-2"
          >
            <MinusCircle className="w-4 h-4" /> Consume
          </button>
        </div>
      </div>

      <div className="space-y-3">
        {events.length === 0 ? (
          <p className="text-slate-500 text-sm italic text-center py-4">Waiting for Kafka events...</p>
        ) : (
          events.map((evt, i) => (
            <div key={i} className="flex items-center justify-between p-3 bg-slate-900/30 rounded-lg border border-slate-700/50 animate-in fade-in slide-in-from-top-4">
              <div className="flex items-center gap-4">
                <span className={`px-2 py-1 text-xs font-bold rounded ${evt.type.includes('RECEIVED') ? 'bg-green-500/10 text-green-400' : 'bg-amber-500/10 text-amber-400'}`}>
                  {evt.type}
                </span>
                <span className="font-mono text-sm text-slate-300">{evt.sku}</span>
              </div>
              <div className="flex items-center gap-6">
                <span className={`font-bold ${evt.type.includes('RECEIVED') ? 'text-green-400' : 'text-amber-400'}`}>
                  {evt.qty}
                </span>
                <span className="text-xs text-slate-500 font-mono">{evt.time}</span>
              </div>
            </div>
          ))
        )}
      </div>
    </div>
  );
}
