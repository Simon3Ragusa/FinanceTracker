export namespace app {
	
	export class BancaJSON {
	    rif: string;
	    data: string;
	    importo: number;
	    descrizione: string;
	    categoria: string;
	
	    static createFrom(source: any = {}) {
	        return new BancaJSON(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rif = source["rif"];
	        this.data = source["data"];
	        this.importo = source["importo"];
	        this.descrizione = source["descrizione"];
	        this.categoria = source["categoria"];
	    }
	}
	export class AbbinatoJSON {
	    banca: BancaJSON;
	    registrato: core.MovimentoJSON;
	
	    static createFrom(source: any = {}) {
	        return new AbbinatoJSON(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.banca = this.convertValues(source["banca"], BancaJSON);
	        this.registrato = this.convertValues(source["registrato"], core.MovimentoJSON);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class MessaggioJSON {
	    id: number;
	    data: string;
	    testo: string;
	    categoria_scritta: string;
	    importo: number;
	    note: string;
	    categoria: string;
	    errore: string;
	
	    static createFrom(source: any = {}) {
	        return new MessaggioJSON(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.data = source["data"];
	        this.testo = source["testo"];
	        this.categoria_scritta = source["categoria_scritta"];
	        this.importo = source["importo"];
	        this.note = source["note"];
	        this.categoria = source["categoria"];
	        this.errore = source["errore"];
	    }
	}
	export class AnteprimaJSON {
	    da_capo: boolean;
	    validi: MessaggioJSON[];
	    da_mappare: MessaggioJSON[];
	    invalidi: MessaggioJSON[];
	    gia_presenti: number;
	    costi_fissi: core.MovimentoJSON[];
	
	    static createFrom(source: any = {}) {
	        return new AnteprimaJSON(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.da_capo = source["da_capo"];
	        this.validi = this.convertValues(source["validi"], MessaggioJSON);
	        this.da_mappare = this.convertValues(source["da_mappare"], MessaggioJSON);
	        this.invalidi = this.convertValues(source["invalidi"], MessaggioJSON);
	        this.gia_presenti = source["gia_presenti"];
	        this.costi_fissi = this.convertValues(source["costi_fissi"], core.MovimentoJSON);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class ImpostazioniIn {
	    saldo_iniziale: number;
	    saldo_iniziale_data: string;
	    output_dir: string;
	    segna_esportati: boolean;
	    log_in_chat: boolean;
	    comandi_chat: boolean;
	    report_mensile: boolean;
	    promemoria_revisione_giorni: number;
	    giorno_stipendio: number;
	    categoria_stipendio: string;
	    obiettivo_risparmio: number;
	    soglia_straordinaria: number;
	
	    static createFrom(source: any = {}) {
	        return new ImpostazioniIn(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.saldo_iniziale = source["saldo_iniziale"];
	        this.saldo_iniziale_data = source["saldo_iniziale_data"];
	        this.output_dir = source["output_dir"];
	        this.segna_esportati = source["segna_esportati"];
	        this.log_in_chat = source["log_in_chat"];
	        this.comandi_chat = source["comandi_chat"];
	        this.report_mensile = source["report_mensile"];
	        this.promemoria_revisione_giorni = source["promemoria_revisione_giorni"];
	        this.giorno_stipendio = source["giorno_stipendio"];
	        this.categoria_stipendio = source["categoria_stipendio"];
	        this.obiettivo_risparmio = source["obiettivo_risparmio"];
	        this.soglia_straordinaria = source["soglia_straordinaria"];
	    }
	}
	export class ConfigurazioneIniziale {
	    impostazioni: ImpostazioniIn;
	    categorie: core.Categoria[];
	    costi_fissi: core.CostoFisso[];
	    budget: core.Budget;
	
	    static createFrom(source: any = {}) {
	        return new ConfigurazioneIniziale(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.impostazioni = this.convertValues(source["impostazioni"], ImpostazioniIn);
	        this.categorie = this.convertValues(source["categorie"], core.Categoria);
	        this.costi_fissi = this.convertValues(source["costi_fissi"], core.CostoFisso);
	        this.budget = this.convertValues(source["budget"], core.Budget);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ConfrontoJSON {
	    inizio: string;
	    fine: string;
	    scartate: number;
	    tolleranza: number;
	    abbinati: AbbinatoJSON[];
	    solo_banca: BancaJSON[];
	    solo_registrati: core.MovimentoJSON[];
	    ignorati: BancaJSON[];
	
	    static createFrom(source: any = {}) {
	        return new ConfrontoJSON(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.inizio = source["inizio"];
	        this.fine = source["fine"];
	        this.scartate = source["scartate"];
	        this.tolleranza = source["tolleranza"];
	        this.abbinati = this.convertValues(source["abbinati"], AbbinatoJSON);
	        this.solo_banca = this.convertValues(source["solo_banca"], BancaJSON);
	        this.solo_registrati = this.convertValues(source["solo_registrati"], core.MovimentoJSON);
	        this.ignorati = this.convertValues(source["ignorati"], BancaJSON);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DaBanca {
	    rif: string;
	    categoria: string;
	    note: string;
	
	    static createFrom(source: any = {}) {
	        return new DaBanca(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rif = source["rif"];
	        this.categoria = source["categoria"];
	        this.note = source["note"];
	    }
	}
	export class EsitoAutomazioni {
	    quando: string;
	    inviati: string[];
	    errore: string;
	
	    static createFrom(source: any = {}) {
	        return new EsitoAutomazioni(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.quando = source["quando"];
	        this.inviati = source["inviati"];
	        this.errore = source["errore"];
	    }
	}
	export class EsitoExportJSON {
	    mesi: string[];
	    aggiunti: number;
	    segnati: number;
	    avviso: string;
	
	    static createFrom(source: any = {}) {
	        return new EsitoExportJSON(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mesi = source["mesi"];
	        this.aggiunti = source["aggiunti"];
	        this.segnati = source["segnati"];
	        this.avviso = source["avviso"];
	    }
	}
	export class FileBanca {
	    nome: string;
	    header: string[];
	    anteprima: string[][];
	    righe: number;
	    mappatura: core.Mappatura;
	
	    static createFrom(source: any = {}) {
	        return new FileBanca(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.nome = source["nome"];
	        this.header = source["header"];
	        this.anteprima = source["anteprima"];
	        this.righe = source["righe"];
	        this.mappatura = this.convertValues(source["mappatura"], core.Mappatura);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class Info {
	    cartella: string;
	    estratti: string;
	    primo_avvio: boolean;
	    versione: string;
	
	    static createFrom(source: any = {}) {
	        return new Info(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cartella = source["cartella"];
	        this.estratti = source["estratti"];
	        this.primo_avvio = source["primo_avvio"];
	        this.versione = source["versione"];
	    }
	}
	
	export class MovimentoIn {
	    data: string;
	    categoria: string;
	    importo: number;
	    note: string;
	
	    static createFrom(source: any = {}) {
	        return new MovimentoIn(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = source["data"];
	        this.categoria = source["categoria"];
	        this.importo = source["importo"];
	        this.note = source["note"];
	    }
	}

}

export namespace chat {
	
	export class Chat {
	    id: number;
	    nome: string;
	    tipo: string;
	
	    static createFrom(source: any = {}) {
	        return new Chat(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.nome = source["nome"];
	        this.tipo = source["tipo"];
	    }
	}
	export class Stato {
	    configurato: boolean;
	    collegato: boolean;
	    utente: string;
	    chat: string;
	    errore: string;
	
	    static createFrom(source: any = {}) {
	        return new Stato(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.configurato = source["configurato"];
	        this.collegato = source["collegato"];
	        this.utente = source["utente"];
	        this.chat = source["chat"];
	        this.errore = source["errore"];
	    }
	}

}

export namespace core {
	
	export class MappaOrdine {
	    Chiavi: string[];
	    Valori: Record<string, number>;
	
	    static createFrom(source: any = {}) {
	        return new MappaOrdine(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Chiavi = source["Chiavi"];
	        this.Valori = source["Valori"];
	    }
	}
	export class Budget {
	    totale: number;
	    categorie: MappaOrdine;
	    riporta_avanzo: boolean;
	    soglia_avviso: number;
	
	    static createFrom(source: any = {}) {
	        return new Budget(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.totale = source["totale"];
	        this.categorie = this.convertValues(source["categorie"], MappaOrdine);
	        this.riporta_avanzo = source["riporta_avanzo"];
	        this.soglia_avviso = source["soglia_avviso"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Categoria {
	    nome: string;
	    tipo: string;
	    alias: string[];
	    escludi_grafico: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Categoria(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.nome = source["nome"];
	        this.tipo = source["tipo"];
	        this.alias = source["alias"];
	        this.escludi_grafico = source["escludi_grafico"];
	    }
	}
	export class Checkpoint {
	    data: string;
	    saldo_reale: number;
	    saldo_stimato: number;
	    rettifica: number;
	    rettifica_rif: string;
	    spese: number;
	    guadagni: number;
	    n_movimenti: number;
	    note: string;
	    creato_il: string;
	    id: string;
	
	    static createFrom(source: any = {}) {
	        return new Checkpoint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = source["data"];
	        this.saldo_reale = source["saldo_reale"];
	        this.saldo_stimato = source["saldo_stimato"];
	        this.rettifica = source["rettifica"];
	        this.rettifica_rif = source["rettifica_rif"];
	        this.spese = source["spese"];
	        this.guadagni = source["guadagni"];
	        this.n_movimenti = source["n_movimenti"];
	        this.note = source["note"];
	        this.creato_il = source["creato_il"];
	        this.id = source["id"];
	    }
	}
	export class CheckpointJSON {
	    data: string;
	    saldo_reale: number;
	    saldo_stimato: number;
	    rettifica: number;
	    rettifica_rif: string;
	    spese: number;
	    guadagni: number;
	    n_movimenti: number;
	    note: string;
	    creato_il: string;
	    id: string;
	    saldo_validato: number;
	    scostamento?: number;
	
	    static createFrom(source: any = {}) {
	        return new CheckpointJSON(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = source["data"];
	        this.saldo_reale = source["saldo_reale"];
	        this.saldo_stimato = source["saldo_stimato"];
	        this.rettifica = source["rettifica"];
	        this.rettifica_rif = source["rettifica_rif"];
	        this.spese = source["spese"];
	        this.guadagni = source["guadagni"];
	        this.n_movimenti = source["n_movimenti"];
	        this.note = source["note"];
	        this.creato_il = source["creato_il"];
	        this.id = source["id"];
	        this.saldo_validato = source["saldo_validato"];
	        this.scostamento = source["scostamento"];
	    }
	}
	export class Confronto {
	    spese: number;
	    guadagni: number;
	    etichetta: string;
	
	    static createFrom(source: any = {}) {
	        return new Confronto(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.spese = source["spese"];
	        this.guadagni = source["guadagni"];
	        this.etichetta = source["etichetta"];
	    }
	}
	export class CostoFisso {
	    descrizione: string;
	    categoria: string;
	    importo: number;
	    giorno: number;
	    dal: string;
	    al: string;
	    attivo: boolean;
	    id: string;
	
	    static createFrom(source: any = {}) {
	        return new CostoFisso(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.descrizione = source["descrizione"];
	        this.categoria = source["categoria"];
	        this.importo = source["importo"];
	        this.giorno = source["giorno"];
	        this.dal = source["dal"];
	        this.al = source["al"];
	        this.attivo = source["attivo"];
	        this.id = source["id"];
	    }
	}
	export class DatiRevisione {
	    inizio: string;
	    checkpoint: CheckpointJSON[];
	    pendenti: MovimentoJSON[];
	
	    static createFrom(source: any = {}) {
	        return new DatiRevisione(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.inizio = source["inizio"];
	        this.checkpoint = this.convertValues(source["checkpoint"], CheckpointJSON);
	        this.pendenti = this.convertValues(source["pendenti"], MovimentoJSON);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DatiPrevisione {
	    oggi: string;
	    inizio: string;
	    fine: string;
	    aggiornato_al: string;
	    giorno_stipendio: number;
	    giorno_auto: boolean;
	    saldo_oggi: number;
	    saldo_prima_stipendio?: number;
	    obiettivo_risparmio: number;
	    target: number;
	    fissi_netto: number;
	    disponibile: number;
	    al_giorno: number;
	    al_giorno_limite: number;
	    spese_variabili: number;
	    spese_totali: number;
	    entrate: number;
	    media_giornaliera: number;
	    giorni_periodo: number;
	    giorni_rimanenti: number;
	    giorni_con_dati: number;
	    dati_indietro: number;
	    giorni_da_proiettare: number;
	    saldo_previsto: number;
	    risparmio_previsto?: number;
	    margine: number;
	    giorno_in_rosso?: string;
	    esito: string;
	    pochi_dati: boolean;
	    frase_esito: string;
	    fissi_futuri: MovimentoJSON[];
	    straordinarie: MovimentoJSON[];
	    serie: any[][];
	    proiezione: any[][];
	
	    static createFrom(source: any = {}) {
	        return new DatiPrevisione(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.oggi = source["oggi"];
	        this.inizio = source["inizio"];
	        this.fine = source["fine"];
	        this.aggiornato_al = source["aggiornato_al"];
	        this.giorno_stipendio = source["giorno_stipendio"];
	        this.giorno_auto = source["giorno_auto"];
	        this.saldo_oggi = source["saldo_oggi"];
	        this.saldo_prima_stipendio = source["saldo_prima_stipendio"];
	        this.obiettivo_risparmio = source["obiettivo_risparmio"];
	        this.target = source["target"];
	        this.fissi_netto = source["fissi_netto"];
	        this.disponibile = source["disponibile"];
	        this.al_giorno = source["al_giorno"];
	        this.al_giorno_limite = source["al_giorno_limite"];
	        this.spese_variabili = source["spese_variabili"];
	        this.spese_totali = source["spese_totali"];
	        this.entrate = source["entrate"];
	        this.media_giornaliera = source["media_giornaliera"];
	        this.giorni_periodo = source["giorni_periodo"];
	        this.giorni_rimanenti = source["giorni_rimanenti"];
	        this.giorni_con_dati = source["giorni_con_dati"];
	        this.dati_indietro = source["dati_indietro"];
	        this.giorni_da_proiettare = source["giorni_da_proiettare"];
	        this.saldo_previsto = source["saldo_previsto"];
	        this.risparmio_previsto = source["risparmio_previsto"];
	        this.margine = source["margine"];
	        this.giorno_in_rosso = source["giorno_in_rosso"];
	        this.esito = source["esito"];
	        this.pochi_dati = source["pochi_dati"];
	        this.frase_esito = source["frase_esito"];
	        this.fissi_futuri = this.convertValues(source["fissi_futuri"], MovimentoJSON);
	        this.straordinarie = this.convertValues(source["straordinarie"], MovimentoJSON);
	        this.serie = source["serie"];
	        this.proiezione = source["proiezione"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class MovimentoJSON {
	    rif: string;
	    data: string;
	    tipo: string;
	    categoria: string;
	    importo: number;
	    note: string;
	    fonte: string;
	
	    static createFrom(source: any = {}) {
	        return new MovimentoJSON(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rif = source["rif"];
	        this.data = source["data"];
	        this.tipo = source["tipo"];
	        this.categoria = source["categoria"];
	        this.importo = source["importo"];
	        this.note = source["note"];
	        this.fonte = source["fonte"];
	    }
	}
	export class VoceBudgetJSON {
	    nome: string;
	    base: number;
	    riporto: number;
	    speso: number;
	    budget: number;
	    rimanente: number;
	    perc: number;
	    sforato: boolean;
	
	    static createFrom(source: any = {}) {
	        return new VoceBudgetJSON(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.nome = source["nome"];
	        this.base = source["base"];
	        this.riporto = source["riporto"];
	        this.speso = source["speso"];
	        this.budget = source["budget"];
	        this.rimanente = source["rimanente"];
	        this.perc = source["perc"];
	        this.sforato = source["sforato"];
	    }
	}
	export class DatiMese {
	    anno: number;
	    mese: number;
	    nome: string;
	    spese: number;
	    guadagni: number;
	    confronto?: Confronto;
	    budget: VoceBudgetJSON[];
	    movimenti: MovimentoJSON[];
	
	    static createFrom(source: any = {}) {
	        return new DatiMese(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.anno = source["anno"];
	        this.mese = source["mese"];
	        this.nome = source["nome"];
	        this.spese = source["spese"];
	        this.guadagni = source["guadagni"];
	        this.confronto = this.convertValues(source["confronto"], Confronto);
	        this.budget = this.convertValues(source["budget"], VoceBudgetJSON);
	        this.movimenti = this.convertValues(source["movimenti"], MovimentoJSON);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Dati {
	    oggi: string;
	    saldo_stimato_oggi: number;
	    impostazioni: Record<string, any>;
	    categorie: Categoria[];
	    costi_fissi: CostoFisso[];
	    budget: Budget;
	    mesi: Record<string, DatiMese>;
	    previsione: DatiPrevisione;
	    revisione: DatiRevisione;
	
	    static createFrom(source: any = {}) {
	        return new Dati(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.oggi = source["oggi"];
	        this.saldo_stimato_oggi = source["saldo_stimato_oggi"];
	        this.impostazioni = source["impostazioni"];
	        this.categorie = this.convertValues(source["categorie"], Categoria);
	        this.costi_fissi = this.convertValues(source["costi_fissi"], CostoFisso);
	        this.budget = this.convertValues(source["budget"], Budget);
	        this.mesi = this.convertValues(source["mesi"], DatiMese, true);
	        this.previsione = this.convertValues(source["previsione"], DatiPrevisione);
	        this.revisione = this.convertValues(source["revisione"], DatiRevisione);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	
	
	export class Mappatura {
	    data?: number;
	    importo?: number;
	    entrate?: number;
	    uscite?: number;
	    descrizione: number[];
	
	    static createFrom(source: any = {}) {
	        return new Mappatura(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.data = source["data"];
	        this.importo = source["importo"];
	        this.entrate = source["entrate"];
	        this.uscite = source["uscite"];
	        this.descrizione = source["descrizione"];
	    }
	}
	

}

