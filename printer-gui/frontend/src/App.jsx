import { useState } from 'react';
import logo from './assets/images/logo-universal.png';
import './App.css';
import { DetectPrinter } from "../wailsjs/go/main/App";

function App() {
    const [ip, setIp] = useState('');
    const [loading, setLoading] = useState(false);
    const [result, setResult] = useState(null);
    const [error, setError] = useState('');

    const updateIp = (e) => setIp(e.target.value);

    function handleDetect() {
        if (!ip) return;
        setLoading(true);
        setResult(null);
        setError('');

        DetectPrinter(ip)
            .then((info) => {
                setResult(info);
            })
            .catch((err) => {
                setError("探测失败: " + err);
            })
            .finally(() => {
                setLoading(false);
            });
    }

    // 辅助函数：根据耗材颜色代码返回 CSS 颜色
    const getMarkerColor = (colorHex) => {
        if (!colorHex) return '#666'; // 默认灰色
        // 有些打印机返回的是 #RRGGBB，有些可能是名字
        if (colorHex.startsWith('#')) return colorHex;
        // 简单的名字映射兜底
        const lower = colorHex.toLowerCase();
        if (lower.includes('cyan') || lower.includes('青色')) return '#00FFFF';
        if (lower.includes('magenta') || lower.includes('品红')) return '#FF00FF';
        if (lower.includes('yellow') || lower.includes('黄色')) return '#FFFF00';
        if (lower.includes('black') || lower.includes('黑色')) return '#000000';
        return '#666'; // 未知颜色
    }

    return (
        <div id="App" style={{ padding: '20px', fontFamily: 'sans-serif' }}>
            <h1>🖨️ 远程打印机特性探测器</h1>
            
            <div className="input-box" style={{ margin: '20px 0' }}>
                <input 
                    className="input" 
                    onChange={updateIp} 
                    value={ip}
                    placeholder="请输入打印机 IP (例如 192.168.1.60)" 
                    type="text"
                    style={{ padding: '10px', width: '300px', marginRight: '10px' }}
                />
                <button 
                    className="btn" 
                    onClick={handleDetect} 
                    disabled={loading}
                    style={{ padding: '10px 20px', cursor: loading ? 'not-allowed' : 'pointer' }}
                >
                    {loading ? '探测中...' : '开始探测'}
                </button>
            </div>

            {error && (
                <div style={{ color: 'red', marginTop: '20px' }}>
                    {error}
                </div>
            )}

            {result && (
                <div className="result-card" style={{ textAlign: 'left', border: '1px solid #ccc', padding: '20px', borderRadius: '8px', maxWidth: '600px', margin: '0 auto', backgroundColor: '#f9f9f9' }}>
                    <div style={{ display: 'flex', alignItems: 'center', marginBottom: '15px' }}>
                        <span style={{ fontSize: '40px', marginRight: '15px' }}>
                            {result.DriverlessSupported ? '✅' : '❌'}
                        </span>
                        <div>
                            <h2 style={{ margin: 0 }}>{result.Name}</h2>
                            <span style={{ color: result.DriverlessSupported ? 'green' : 'red', fontWeight: 'bold' }}>
                                {result.DriverlessSupported ? '支持无驱动打印' : '可能不支持无驱动打印'}
                            </span>
                        </div>
                    </div>

                    {/* 耗材/墨量状态显示 */}
                    {result.Markers && result.Markers.length > 0 && (
                        <div style={{ marginBottom: '20px', padding: '15px', backgroundColor: '#fff', borderRadius: '8px', border: '1px solid #eee' }}>
                            <strong>🧪 耗材状态:</strong>
                            <div style={{ marginTop: '10px' }}>
                                {result.Markers.map((m, index) => (
                                    <div key={index} style={{ marginBottom: '8px', display: 'flex', alignItems: 'center' }}>
                                        <div style={{ width: '120px', fontSize: '13px', marginRight: '10px', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }} title={m.Name}>
                                            {m.Name} ({m.Type})
                                        </div>
                                        <div style={{ flexGrow: 1, height: '16px', backgroundColor: '#e0e0e0', borderRadius: '8px', overflow: 'hidden', position: 'relative' }}>
                                            <div style={{ 
                                                width: `${m.Level}%`, 
                                                height: '100%', 
                                                backgroundColor: getMarkerColor(m.Color),
                                                transition: 'width 0.5s ease-in-out'
                                            }}></div>
                                            <span style={{ 
                                                position: 'absolute', 
                                                left: '50%', 
                                                top: '50%', 
                                                transform: 'translate(-50%, -50%)', 
                                                fontSize: '10px', 
                                                color: (m.Level > 50 && m.Color && m.Color.startsWith('#') && parseInt(m.Color.slice(1,7), 16) > 0x888888) ? '#333' : '#fff', // 根据颜色调整文本颜色
                                                fontWeight: 'bold',
                                                textShadow: '0 0 2px rgba(0,0,0,0.5)' // 增加阴影以防背景太深看不清
                                            }}>
                                                {m.Level}%
                                            </span>
                                        </div>
                                    </div>
                                ))}
                            </div>
                        </div>
                    )}

                    <div style={{ marginBottom: '10px' }}>
                        <strong>IPP 版本:</strong>
                        <div style={{ marginTop: '5px' }}>
                            {result.IPPVersions && result.IPPVersions.map(v => (
                                <span key={v} style={{ display: 'inline-block', background: '#e1f5fe', padding: '2px 8px', borderRadius: '4px', marginRight: '5px', fontSize: '14px' }}>{v}</span>
                            ))}
                        </div>
                    </div>

                    <div style={{ marginBottom: '10px' }}>
                        <strong>支持的文档格式:</strong>
                        <ul style={{ marginTop: '5px', paddingLeft: '20px' }}>
                            {result.DocumentFormats && result.DocumentFormats.map(f => (
                                <li key={f}>{f}</li>
                            ))}
                        </ul>
                    </div>

                    <div>
                        <strong>详细特性:</strong>
                        <ul style={{ marginTop: '5px', paddingLeft: '20px', fontSize: '13px', color: '#666' }}>
                            {result.OtherFeatures && result.OtherFeatures.map((f, index) => (
                                <li key={index}>{f}</li>
                            ))}
                        </ul>
                    </div>
                </div>
            )}
        </div>
    )
}

export default App