export namespace internal {
	
	export class Usage {
	    MillisecondsElapsed: number;
	    Key: string;
	
	    static createFrom(source: any = {}) {
	        return new Usage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.MillisecondsElapsed = source["MillisecondsElapsed"];
	        this.Key = source["Key"];
	    }
	}

}

