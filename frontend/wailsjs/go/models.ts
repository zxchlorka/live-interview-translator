export namespace audio {
	
	export class Device {
	    ID: string;
	    Name: string;
	
	    static createFrom(source: any = {}) {
	        return new Device(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.Name = source["Name"];
	    }
	}
	export class Source {
	    ID: string;
	    Name: string;
	
	    static createFrom(source: any = {}) {
	        return new Source(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.Name = source["Name"];
	    }
	}

}

export namespace review {
	
	export class QA {
	    question: string;
	    questionTranslated: string;
	    answer: string;
	
	    static createFrom(source: any = {}) {
	        return new QA(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.question = source["question"];
	        this.questionTranslated = source["questionTranslated"];
	        this.answer = source["answer"];
	    }
	}
	export class Weak {
	    question: string;
	    answer: string;
	    why: string;
	    better: string;
	
	    static createFrom(source: any = {}) {
	        return new Weak(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.question = source["question"];
	        this.answer = source["answer"];
	        this.why = source["why"];
	        this.better = source["better"];
	    }
	}
	export class Review {
	    summary: string;
	    agreements: string[];
	    questions: QA[];
	    weak: Weak[];
	
	    static createFrom(source: any = {}) {
	        return new Review(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.summary = source["summary"];
	        this.agreements = source["agreements"];
	        this.questions = this.convertValues(source["questions"], QA);
	        this.weak = this.convertValues(source["weak"], Weak);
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

}

export namespace session {
	
	export class Line {
	    id: string;
	    speaker: string;
	    original: string;
	    translated: string;
	    final: boolean;
	    // Go type: time
	    at: any;
	
	    static createFrom(source: any = {}) {
	        return new Line(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.speaker = source["speaker"];
	        this.original = source["original"];
	        this.translated = source["translated"];
	        this.final = source["final"];
	        this.at = this.convertValues(source["at"], null);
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

}

export namespace settings {
	
	export class Settings {
	    provider: string;
	    model: string;
	    textModel: string;
	    myLang: string;
	    theirLang: string;
	    speechMode: string;
	    voiceMode: string;
	    voicePreset: string;
	    hotkey: string;
	    micId: string;
	    sourceId: string;
	    virtualMicId: string;
	    defaultMicFallback: boolean;
	    uiLang: string;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.provider = source["provider"];
	        this.model = source["model"];
	        this.textModel = source["textModel"];
	        this.myLang = source["myLang"];
	        this.theirLang = source["theirLang"];
	        this.speechMode = source["speechMode"];
	        this.voiceMode = source["voiceMode"];
	        this.voicePreset = source["voicePreset"];
	        this.hotkey = source["hotkey"];
	        this.micId = source["micId"];
	        this.sourceId = source["sourceId"];
	        this.virtualMicId = source["virtualMicId"];
	        this.defaultMicFallback = source["defaultMicFallback"];
	        this.uiLang = source["uiLang"];
	    }
	}

}

export namespace store {
	
	export class Call {
	    id: string;
	    title: string;
	    // Go type: time
	    startedAt: any;
	    // Go type: time
	    endedAt?: any;
	    lines: session.Line[];
	    review?: review.Review;
	
	    static createFrom(source: any = {}) {
	        return new Call(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.startedAt = this.convertValues(source["startedAt"], null);
	        this.endedAt = this.convertValues(source["endedAt"], null);
	        this.lines = this.convertValues(source["lines"], session.Line);
	        this.review = this.convertValues(source["review"], review.Review);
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

}

