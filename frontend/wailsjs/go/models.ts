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

