import express, { Request, Response, NextFunction } from 'express';
import cors from 'cors';
import axios, { AxiosInstance } from 'axios';
import * as fs from 'fs';
import * as path from 'path';

const DEFAULT_GOLANG_ENGINE_URL = 'http://localhost:8080';
const DEFAULT_PORT = 3000;
const DEFAULT_DATA_DIR = path.join(__dirname, '..', '..', 'data', 'samples');

interface GraphData {
  patients: any[];
  visits: any[];
}

interface SuspiciousCommunity {
  id: string;
  patientIds: string[];
  visitIds: string[];
  score: number;
  patternTypes: string[];
}

interface DetectionResult {
  communities: SuspiciousCommunity[];
  stats: {
    totalPatients: number;
    totalVisits: number;
    suspiciousCommunities: number;
    suspiciousEdges: number;
  };
}

interface GraphStats {
  patientCount: number;
  visitCount: number;
  edgeCount: number;
  density: number;
}

interface FullGraphData {
  patients: PatientNode[];
  visits: VisitNode[];
  edges: EdgeData[];
}

interface PatientNode {
  id: string;
  name: string;
  idCard: string;
  visitCard: string;
  address: string;
}

interface VisitNode {
  id: string;
  patientId: string;
  visitDate: string;
  dept: string;
  visitType: string;
}

interface EdgeData {
  source: string;
  target: string;
  weight: number;
  edgeType: string;
}

class GolangEngineProxy {
  private client: AxiosInstance;
  private cachedStats: GraphStats | null = null;
  private cachedGraphData: FullGraphData | null = null;

  constructor(private engineUrl: string) {
    this.client = axios.create({
      baseURL: engineUrl,
      timeout: 60000,
      headers: { 'Content-Type': 'application/json' },
    });
  }

  async uploadGraph(data: GraphData): Promise<void> {
    await this.client.post('/api/graph/upload', data);
    this.cachedStats = null; // Invalidate cache
    // Cache graph data for D3.js visualization
    const patients: PatientNode[] = data.patients.map(p => ({
      id: p.patient_id || p.id,
      name: p.name,
      idCard: p.id_card || p.idCard,
      visitCard: p.visit_card || p.visitCard,
      address: p.address,
    }));
    const visits: VisitNode[] = data.visits.map(v => ({
      id: v.visit_id || v.id,
      patientId: v.patient_id || v.patientId,
      visitDate: v.visit_date || v.visitDate,
      dept: v.dept,
      visitType: v.visit_type || v.visitType,
    }));
    // Build edges from patient-visit relationships
    const edges: EdgeData[] = [];
    visits.forEach(v => {
      edges.push({
        source: v.patientId,
        target: v.id,
        weight: 1,
        edgeType: 'visit',
      });
    });
    this.cachedGraphData = { patients, visits, edges };
  }

  getGraphData(): FullGraphData | null {
    return this.cachedGraphData;
  }

  async detectCommunities(threshold: number): Promise<DetectionResult> {
    const response = await this.client.post('/api/detect', { threshold });
    return response.data;
  }

  async getCommunities(): Promise<SuspiciousCommunity[]> {
    const response = await this.client.get('/api/communities');
    return response.data.communities || [];
  }

  async getCommunity(id: string): Promise<any> {
    const response = await this.client.get(`/api/community/${id}`);
    return response.data;
  }

  async getStats(): Promise<GraphStats> {
    if (this.cachedStats) {
      return this.cachedStats;
    }
    const response = await this.client.get('/api/stats');
    this.cachedStats = response.data;
    return response.data;
  }

  async healthCheck(): Promise<boolean> {
    try {
      await this.client.get('/api/stats');
      return true;
    } catch {
      return false;
    }
  }
}

const app = express();
app.use(cors());
app.use(express.json({ limit: '50mb' }));

// Initialize proxy
const engineUrl = process.env.GOLANG_ENGINE_URL || DEFAULT_GOLANG_ENGINE_URL;
const proxy = new GolangEngineProxy(engineUrl);

// Middleware for logging
app.use((req: Request, _res: Response, next: NextFunction) => {
  console.log(`[${new Date().toISOString()}] ${req.method} ${req.path}`);
  next();
});

// Health check
app.get('/health', (_req: Request, res: Response) => {
  res.json({ status: 'ok', engineUrl });
});

// Engine status
app.get('/api/engine/status', async (_req: Request, res: Response) => {
  try {
    const healthy = await proxy.healthCheck();
    const stats = healthy ? await proxy.getStats() : null;
    res.json({
      connected: healthy,
      engineUrl,
      stats,
    });
  } catch (error) {
    res.json({
      connected: false,
      engineUrl,
      error: (error as Error).message,
    });
  }
});

// Upload graph data
app.post('/api/graph/upload', async (req: Request, res: Response) => {
  try {
    const data: GraphData = req.body;
    if (!data.patients || !data.visits) {
      res.status(400).json({ error: 'Missing patients or visits data' });
      return;
    }
    await proxy.uploadGraph(data);
    res.json({ success: true, message: 'Graph uploaded successfully' });
  } catch (error) {
    console.error('Upload error:', error);
    res.status(500).json({ error: `Failed to upload graph: ${(error as Error).message}` });
  }
});

// Trigger detection
app.post('/api/detect', async (req: Request, res: Response) => {
  try {
    const threshold = req.body.threshold || 10.0;
    const result = await proxy.detectCommunities(threshold);
    res.json(result);
  } catch (error) {
    console.error('Detection error:', error);
    res.status(500).json({ error: `Detection failed: ${(error as Error).message}` });
  }
});

// Get all communities
app.get('/api/communities', async (_req: Request, res: Response) => {
  try {
    const communities = await proxy.getCommunities();
    res.json({ communities });
  } catch (error) {
    console.error('Get communities error:', error);
    res.status(500).json({ error: `Failed to get communities: ${(error as Error).message}` });
  }
});

// Get community details
app.get('/api/community/:id', async (req: Request, res: Response) => {
  try {
    const community = await proxy.getCommunity(req.params.id);
    res.json(community);
  } catch (error) {
    console.error('Get community error:', error);
    res.status(500).json({ error: `Failed to get community: ${(error as Error).message}` });
  }
});

// Get graph statistics
app.get('/api/stats', async (_req: Request, res: Response) => {
  try {
    const stats = await proxy.getStats();
    res.json(stats);
  } catch (error) {
    console.error('Get stats error:', error);
    res.status(500).json({ error: `Failed to get stats: ${(error as Error).message}` });
  }
});

// Get full graph data (for D3.js visualization)
app.get('/api/graph', async (_req: Request, res: Response) => {
  try {
    const graphData = proxy.getGraphData();
    if (!graphData) {
      res.status(404).json({ error: 'No graph data available. Please upload graph data first.' });
      return;
    }
    res.json(graphData);
  } catch (error) {
    console.error('Get graph error:', error);
    res.status(500).json({ error: `Failed to get graph: ${(error as Error).message}` });
  }
});

// Serve static files from public directory
const publicDir = path.join(__dirname, '..', 'public');
if (fs.existsSync(publicDir)) {
  app.use(express.static(publicDir));
}

// File upload endpoint (for Python adapter output)
app.post('/api/upload', (req: Request, res: Response) => {
  try {
    const { graphPath } = req.body;
    if (!graphPath) {
      res.status(400).json({ error: 'Missing graphPath' });
      return;
    }

    if (!fs.existsSync(graphPath)) {
      res.status(404).json({ error: `File not found: ${graphPath}` });
      return;
    }

    const content = fs.readFileSync(graphPath, 'utf-8');
    const graphData = JSON.parse(content);

    res.json({ success: true, data: graphData });
  } catch (error) {
    res.status(500).json({ error: (error as Error).message });
  }
});

// Error handling middleware
app.use((err: Error, _req: Request, res: Response, _next: NextFunction) => {
  console.error('Unhandled error:', err);
  res.status(500).json({ error: 'Internal server error' });
});

// Start server
const port = parseInt(process.env.PORT || String(DEFAULT_PORT), 10);

app.listen(port, () => {
  console.log(`
===============================================
  MPI Ring Detector - Web Server
===============================================
  Port: ${port}
  Engine URL: ${engineUrl}
  Static files: ${publicDir}

  Endpoints:
    GET  /health              - Health check
    GET  /api/engine/status   - Engine connection status
    POST /api/graph/upload    - Upload graph data
    POST /api/detect          - Run detection
    GET  /api/communities    - List communities
    GET  /api/community/:id   - Community details
    GET  /api/stats           - Graph statistics
    GET  /api/graph           - Full graph data

  Static (if public/ exists):
    /index.html  - Graph visualization
    /dashboard.html - Dashboard view
===============================================
  `);
});

export default app;
