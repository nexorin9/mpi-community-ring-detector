#!/usr/bin/env node

import { Command } from 'commander';
import axios, { AxiosInstance } from 'axios';
import * as chalk from 'chalk';
import * as fs from 'fs';
import * as path from 'path';
import { spawn, ChildProcess } from 'child_process';
import ProgressBar from 'progress';
import * as yaml from 'js-yaml';

const DEFAULT_ENGINE_URL = 'http://localhost:8080';
const DEFAULT_OUTPUT_DIR = './output';
const DEFAULT_CONFIG_PATH = 'config.yaml';
const DEFAULT_LOG_DIR = 'logs';
const DEFAULT_LOG_FILE = 'detection.log';

interface LogLevel {
  debug: 'debug';
  info: 'info';
  warn: 'warn';
  error: 'error';
}

type LogLevelName = keyof LogLevel;

class Logger {
  private level: LogLevelName;
  private logDir: string;
  private logFile: string;
  private verbose: boolean;

  constructor(level: LogLevelName = 'info', verbose: boolean = false, logDir: string = DEFAULT_LOG_DIR, logFile: string = DEFAULT_LOG_FILE) {
    this.level = level;
    this.verbose = verbose;
    this.logDir = logDir;
    this.logFile = logFile;
    this.ensureLogDir();
  }

  private ensureLogDir(): void {
    if (!fs.existsSync(this.logDir)) {
      fs.mkdirSync(this.logDir, { recursive: true });
    }
  }

  private getTimestamp(): string {
    return new Date().toISOString();
  }

  private formatMessage(level: LogLevelName, message: string, meta?: any): string {
    const timestamp = this.getTimestamp();
    const metaStr = meta ? ` ${JSON.stringify(meta)}` : '';
    return `${timestamp} - ${level.toUpperCase()} - ${message}${metaStr}`;
  }

  private shouldLog(level: LogLevelName): boolean {
    const levels: LogLevelName[] = ['debug', 'info', 'warn', 'error'];
    const currentLevelIndex = levels.indexOf(this.level);
    const messageLevelIndex = levels.indexOf(level);
    return messageLevelIndex >= currentLevelIndex;
  }

  private writeToFile(message: string): void {
    try {
      const logPath = path.join(this.logDir, this.logFile);
      fs.appendFileSync(logPath, message + '\n');
    } catch (error) {
      // Silently fail if we can't write to log file
    }
  }

  debug(message: string, meta?: any): void {
    if (this.shouldLog('debug')) {
      const formatted = this.formatMessage('debug', message, meta);
      if (this.verbose) {
        console.log(chalk.gray(formatted));
      }
      this.writeToFile(formatted);
    }
  }

  info(message: string, meta?: any): void {
    if (this.shouldLog('info')) {
      const formatted = this.formatMessage('info', message, meta);
      if (this.verbose) {
        console.log(chalk.blue(formatted));
      }
      this.writeToFile(formatted);
    }
  }

  warn(message: string, meta?: any): void {
    if (this.shouldLog('warn')) {
      const formatted = this.formatMessage('warn', message, meta);
      console.warn(chalk.yellow(formatted));
      this.writeToFile(formatted);
    }
  }

  error(message: string, meta?: any): void {
    if (this.shouldLog('error')) {
      const formatted = this.formatMessage('error', message, meta);
      console.error(chalk.red(formatted));
      this.writeToFile(formatted);
    }
  }

  log(message: string): void {
    console.log(message);
  }
}

let logger: Logger;

function getLogger(): Logger {
  if (!logger) {
    logger = new Logger('info', false);
  }
  return logger;
}

function setupLogger(verbose: boolean = false, logDir: string = DEFAULT_LOG_DIR): Logger {
  const level: LogLevelName = verbose ? 'debug' : 'info';
  logger = new Logger(level, verbose, logDir, DEFAULT_LOG_FILE);
  return logger;
}

interface Config {
  detection?: {
    threshold?: number;
    weights?: {
      high_risk_edge?: number;
      visit_overlap?: number;
      address_overlap?: number;
    };
  };
  community?: {
    resolution?: number;
  };
  blast_radius?: {
    avg_billing_per_visit?: number;
    avg_billing_per_patient?: number;
  };
  api?: {
    address?: string;
    timeout?: number;
  };
  logging?: {
    level?: string;
  };
}

function loadConfig(configPath?: string): Config {
  if (configPath === undefined) {
    // Try default paths
    const defaultPaths = [
      'config.yaml',
      '../config.yaml',
      '../../config.yaml',
    ];
    for (const p of defaultPaths) {
      if (fs.existsSync(p)) {
        configPath = p;
        break;
      }
    }
  }

  if (configPath === undefined || !fs.existsSync(configPath)) {
    return {};
  }

  try {
    const content = fs.readFileSync(configPath, 'utf-8');
    return yaml.load(content) as Config || {};
  } catch {
    return {};
  }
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

interface EngineClient {
  apiUrl: string;
  client: AxiosInstance;
  engineProcess: ChildProcess | null;
}

async function createEngineClient(engineUrl: string): Promise<EngineClient> {
  const client = axios.create({
    baseURL: engineUrl,
    timeout: 30000,
    headers: { 'Content-Type': 'application/json' },
  });

  // Test connection
  try {
    await client.get('/api/stats');
  } catch (error) {
    throw new Error(`Cannot connect to Golang engine at ${engineUrl}. Is the server running?`);
  }

  return {
    apiUrl: engineUrl,
    client,
    engineProcess: null,
  };
}

async function startEngineIfNeeded(engineUrl: string): Promise<EngineClient> {
  try {
    return await createEngineClient(engineUrl);
  } catch {
    console.log(chalk.yellow('Golang engine not running. Starting...'));

    const engineBin = process.platform === 'win32'
      ? 'mpi-ring-detect.exe'
      : 'mpi-ring-detect';

    const possiblePaths = [
      path.join(__dirname, '..', '..', 'go', 'mpi-ring-detect'),
      path.join(__dirname, '..', '..', '..', 'go', 'mpi-ring-detect'),
      engineBin,
    ];

    let engineProcess: ChildProcess | null = null;

    for (const enginePath of possiblePaths) {
      if (fs.existsSync(enginePath)) {
        engineProcess = spawn(enginePath, ['--server'], {
          stdio: 'pipe',
          detached: false,
        });
        break;
      }
    }

    if (!engineProcess) {
      throw new Error('Golang engine binary not found. Please build with: cd src/go && make build');
    }

    // Wait for engine to start
    await new Promise(resolve => setTimeout(resolve, 2000));

    return await createEngineClient(engineUrl);
  }
}

async function detect(
  engine: EngineClient,
  patientsFile: string,
  visitsFile: string,
  outputDir: string,
  threshold: number
): Promise<DetectionResult> {
  const log = getLogger();

  console.log(chalk.blue('\n=== MPI Ring Detection ===\n'));
  console.log(chalk.gray(`Patients: ${patientsFile}`));
  console.log(chalk.gray(`Visits: ${visitsFile}`));
  console.log(chalk.gray(`Threshold: ${threshold}\n`));

  // Load patients data with progress
  log.info('Loading patients data...');
  let patientsData: any;
  let visitsData: any;

  if (patientsFile.endsWith('.json')) {
    const patientsContent = fs.readFileSync(patientsFile, 'utf-8');
    patientsData = JSON.parse(patientsContent);
  } else {
    // CSV format - parse and convert
    const patientsContent = fs.readFileSync(patientsFile, 'utf-8');
    const lines = patientsContent.split('\n').filter(line => line.trim());
    if (lines.length < 2) {
      throw new Error('Invalid patients CSV file');
    }
    const headers = lines[0].split(',').map(h => h.trim().toLowerCase());
    const patientIdIdx = headers.findIndex(h => h === 'patient_id' || h === 'id');
    patientsData = lines.slice(1).map(line => {
      const values = line.split(',');
      const obj: any = {};
      headers.forEach((h, i) => {
        obj[h] = values[i]?.trim();
      });
      if (patientIdIdx >= 0) {
        obj.patient_id = values[patientIdIdx];
      }
      return obj;
    });
  }

  const patientBar = new ProgressBar(`  Loading [:bar] :percent (:current/:total patients)`, {
    total: patientsData.length || 1,
    width: 30,
    complete: '=',
    incomplete: ' ',
  });
  patientBar.tick(patientsData.length);

  log.info(`Loaded ${patientsData.length} patients`);

  // Load visits data with progress
  console.log(chalk.yellow('\nLoading visits data...'));

  if (visitsFile.endsWith('.json')) {
    visitsData = JSON.parse(fs.readFileSync(visitsFile, 'utf-8'));
  } else {
    const visitsContent = fs.readFileSync(visitsFile, 'utf-8');
    const lines = visitsContent.split('\n').filter(line => line.trim());
    if (lines.length >= 2) {
      const headers = lines[0].split(',').map(h => h.trim().toLowerCase());
      visitsData = lines.slice(1).map(line => {
        const values = line.split(',');
        const obj: any = {};
        headers.forEach((h, i) => {
          obj[h] = values[i]?.trim();
        });
        return obj;
      });
    } else {
      visitsData = [];
    }
  }

  const visitBar = new ProgressBar(`  Loading [:bar] :percent (:current/:total visits)`, {
    total: visitsData.length || 1,
    width: 30,
    complete: '=',
    incomplete: ' ',
  });
  visitBar.tick(visitsData.length);

  log.info(`Loaded ${visitsData.length} visits`);

  // Upload graph data with progress
  console.log(chalk.yellow('\nUploading graph to engine...'));
  log.info('Uploading graph to engine...');

  const uploadBar = new ProgressBar(`  Uploading [:bar] :percent`, {
    total: 100,
    width: 30,
    complete: '=',
    incomplete: ' ',
  });

  const uploadInterval = setInterval(() => {
    uploadBar.tick(20);
    if (uploadBar.curr >= 80) {
      clearInterval(uploadInterval);
    }
  }, 100);

  const graphPayload = {
    patients: patientsData,
    visits: visitsData,
  };

  try {
    await engine.client.post('/api/graph/upload', graphPayload);
  } finally {
    clearInterval(uploadInterval);
    uploadBar.tick(100);
  }

  log.info('Graph uploaded successfully');

  // Trigger detection with progress
  console.log(chalk.yellow('\nRunning community detection...\n'));
  log.info('Running community detection...');

  const detectBar = new ProgressBar(`  Detecting [:bar] :percent :etas remaining`, {
    total: 100,
    width: 30,
    complete: '=',
    incomplete: ' ',
  });

  const detectInterval = setInterval(() => {
    detectBar.tick(15);
    if (detectBar.curr >= 90) {
      clearInterval(detectInterval);
    }
  }, 200);

  let result: DetectionResult;
  try {
    const detectResponse = await engine.client.post('/api/detect', { threshold });
    result = detectResponse.data;
  } finally {
    clearInterval(detectInterval);
    detectBar.tick(100);
  }

  log.info('Detection completed', { communities: result.communities.length });

  // Save output
  if (!fs.existsSync(outputDir)) {
    fs.mkdirSync(outputDir, { recursive: true });
  }

  const outputPath = path.join(outputDir, 'detection_result.json');
  fs.writeFileSync(outputPath, JSON.stringify(result, null, 2));
  log.info(`Results saved to: ${outputPath}`);
  console.log(chalk.green(`\nResults saved to: ${outputPath}\n`));

  return result;
}

function printReport(result: DetectionResult): void {
  console.log(chalk.blue('\n=== Detection Report ===\n'));

  const stats = result.stats;
  console.log(chalk.white('Statistics:'));
  console.log(chalk.gray(`  Total Patients:     ${stats.totalPatients}`));
  console.log(chalk.gray(`  Total Visits:       ${stats.totalVisits}`));
  console.log(chalk.gray(`  Suspicious Communities: ${stats.suspiciousCommunities}`));
  console.log(chalk.gray(`  Suspicious Edges:   ${stats.suspiciousEdges}\n`));

  if (result.communities.length === 0) {
    console.log(chalk.green('No suspicious communities detected.'));
    return;
  }

  console.log(chalk.red('\nSuspicious Communities (ranked by score):\n'));

  // Sort by score descending
  const sorted = [...result.communities].sort((a, b) => b.score - a.score);

  console.log(chalk.white('Rank | Score | Patients | Visits | Patterns'));
  console.log(chalk.gray('-'.repeat(70)));

  sorted.forEach((community, index) => {
    const rank = (index + 1).toString().padStart(4);
    const score = community.score.toFixed(1).padStart(6);
    const patients = community.patientIds.length.toString().padStart(8);
    const visits = community.visitIds.length.toString().padStart(6);
    const patterns = community.patternTypes.join(', ') || 'N/A';

    const colorFn = community.score > 20 ? chalk.red : community.score > 10 ? chalk.yellow : chalk.white;
    console.log(colorFn(`${rank} | ${score} | ${patients} | ${visits} | ${patterns}`));
  });

  console.log('');
}

async function exportResults(
  result: DetectionResult,
  format: 'json' | 'csv',
  outputPath: string
): Promise<void> {
  console.log(chalk.blue(`\nExporting to ${format.toUpperCase()}...`));

  if (format === 'json') {
    fs.writeFileSync(outputPath, JSON.stringify(result, null, 2));
  } else {
    // CSV export
    const lines = ['community_id,patient_id,visit_id,score,pattern'];
    result.communities.forEach(community => {
      community.patientIds.forEach(patientId => {
        lines.push(`${community.id},${patientId},,${community.score},${community.patternTypes.join(';')}`);
      });
      community.visitIds.forEach(visitId => {
        lines.push(`${community.id},,${visitId},${community.score},${community.patternTypes.join(';')}`);
      });
    });
    fs.writeFileSync(outputPath, lines.join('\n'));
  }

  console.log(chalk.green(`Exported to: ${outputPath}\n`));
}

async function getStatus(engineUrl: string): Promise<void> {
  try {
    const client = await createEngineClient(engineUrl);
    const statsResponse = await client.client.get('/api/stats');
    const stats = statsResponse.data;

    console.log(chalk.green('\n=== Engine Status: ONLINE ===\n'));
    console.log(chalk.white(`Engine URL: ${engineUrl}`));
    console.log(chalk.gray(`Patients loaded: ${stats.patientCount || 0}`));
    console.log(chalk.gray(`Visits loaded: ${stats.visitCount || 0}`));
    console.log(chalk.gray(`Edges: ${stats.edgeCount || 0}\n`));
  } catch (error) {
    console.log(chalk.red('\n=== Engine Status: OFFLINE ===\n'));
    console.log(chalk.gray(`Cannot connect to ${engineUrl}\n`));
  }
}

const program = new Command();

program
  .name('mpi-ring-ts')
  .description('MPI Community Ring Detector - TypeScript CLI')
  .version('1.0.0');

program
  .command('detect')
  .description('Run community detection on patient data')
  .requiredOption('--patients <file>', 'Patients JSON file')
  .requiredOption('--visits <file>', 'Visits JSON file')
  .option('--output <dir>', 'Output directory', DEFAULT_OUTPUT_DIR)
  .option('--threshold <score>', 'Suspicious threshold (default: from config file)')
  .option('--engine-url <url>', 'Golang engine URL', DEFAULT_ENGINE_URL)
  .option('--auto-start', 'Auto-start Golang engine if not running', false)
  .option('--config <path>', 'Config file path', DEFAULT_CONFIG_PATH)
  .option('--verbose', 'Enable verbose output (DEBUG level logging)', false)
  .action(async (options) => {
    try {
      // Setup logger
      const log = setupLogger(options.verbose);

      // Load configuration
      const cfg = loadConfig(options.config);
      const detectionConfig = cfg.detection || {};

      // Use threshold from command line, or fall back to config file, or use default
      let threshold = 10.0;
      if (options.threshold !== undefined) {
        threshold = parseFloat(options.threshold);
      } else if (detectionConfig.threshold !== undefined) {
        threshold = detectionConfig.threshold;
      }

      log.info('===== 开始患者身份串线检测 =====');
      log.info(`患者数据: ${options.patients}`);
      log.info(`就诊数据: ${options.visits}`);
      log.info(`输出目录: ${options.output}`);
      log.info(`异常阈值: ${threshold}`);
      log.info(`引擎地址: ${options.engineUrl}`);
      if (options.config) {
        log.info(`配置文件: ${options.config}`);
      }

      const engine = options.autoStart
        ? await startEngineIfNeeded(options.engineUrl)
        : await createEngineClient(options.engineUrl);

      const result = await detect(
        engine,
        options.patients,
        options.visits,
        options.output,
        threshold
      );

      log.info('===== 检测完成 =====');
      printReport(result);
    } catch (error) {
      getLogger().error(`检测过程出错: ${(error as Error).message}`);
      console.error(chalk.red(`\nError: ${(error as Error).message}\n`));
      process.exit(1);
    }
  });

program
  .command('report')
  .description('Display report from previous detection results')
  .requiredOption('--input <file>', 'Detection result JSON file')
  .action(async (options) => {
    try {
      const content = fs.readFileSync(options.input, 'utf-8');
      const result: DetectionResult = JSON.parse(content);
      printReport(result);
    } catch (error) {
      console.error(chalk.red(`\nError: ${(error as Error).message}\n`));
      process.exit(1);
    }
  });

program
  .command('export')
  .description('Export detection results to JSON or CSV')
  .requiredOption('--input <file>', 'Detection result JSON file')
  .requiredOption('--format <json|csv>', 'Export format')
  .requiredOption('--output <file>', 'Output file path')
  .action(async (options) => {
    try {
      const content = fs.readFileSync(options.input, 'utf-8');
      const result: DetectionResult = JSON.parse(content);
      await exportResults(result, options.format as 'json' | 'csv', options.output);
    } catch (error) {
      console.error(chalk.red(`\nError: ${(error as Error).message}\n`));
      process.exit(1);
    }
  });

program
  .command('status')
  .description('Check Golang engine status')
  .option('--engine-url <url>', 'Golang engine URL', DEFAULT_ENGINE_URL)
  .action(async (options) => {
    await getStatus(options.engineUrl);
  });

program.parse(process.argv);

if (process.argv.length === 2) {
  program.help();
}
