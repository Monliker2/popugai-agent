export namespace manager {

	export class HostConfig {
	    Host: string;
	    IdentityFile: string;
	    RawNodes: any[];

	    static createFrom(source: any = {}) {
	        return new HostConfig(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Host = source["Host"];
	        this.IdentityFile = source["IdentityFile"];
	        this.RawNodes = source["RawNodes"];
	    }
	}
	export class KeyInfo {
	    Name: string;
	    Path: string;

	    static createFrom(source: any = {}) {
	        return new KeyInfo(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Name = source["Name"];
	        this.Path = source["Path"];
	    }
	}

}
